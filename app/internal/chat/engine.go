package chat

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// TurnTimeout bounds a turn nobody stops. It is generous: a turn under a
// warn budget may think and write up to the output ceiling, and the user
// can press Stop at any point.
const TurnTimeout = 30 * time.Minute

// ChatTurn is a turn in progress, as a client that has just arrived
// needs it: enough to carry on from the progress events that follow.
type ChatTurn struct {
	StartedAt time.Time `json:"started_at"`
	// Seq is the number of the last progress report; the next event to
	// arrive carries Seq+1.
	Seq int `json:"seq"`
	// Call is the turn's current call to the model, from 1; 0 before the
	// first has said anything.
	Call int `json:"call"`
	// Text is what the current call has written so far.
	Text string `json:"text"`
	// Used is the turn's output so far, in tokens, against Budget.
	Used       int  `json:"used"`
	Budget     int  `json:"budget"`
	OverBudget bool `json:"over_budget"`
}

// Hooks is how an Engine tells its host what happened. Both are called
// from the turn's goroutine and must not block.
type Hooks struct {
	// Progress: a turn got further. text is what was written since the
	// last report; turn is the whole state after it.
	Progress func(ref ChatRef, turn ChatTurn, text string)
	// Changed: the chat's history changed, or a turn started or ended.
	Changed func(ref ChatRef, running bool)
}

// Engine runs the turns of one vault's chats, one at a time for each
// chat, and keeps what they say.
type Engine struct {
	store *Store
	hooks Hooks
	// now is the clock; tests move it.
	now func() time.Time

	base   context.Context
	cancel context.CancelCauseFunc
	wg     sync.WaitGroup

	mu     sync.Mutex
	closed bool
	turns  map[string]*running // by the chat's file id

	// deciding serialises the review of one chat's pending edits, so an
	// edit accepted twice at once is applied once.
	deciding fsutil.KeyedMutex
}

// running is a turn in progress. A nil cancel is a turn still being
// prepared: the chat is taken, but there is nothing to stop yet.
type running struct {
	cancel context.CancelCauseFunc
	state  ChatTurn
}

// NewEngine is an engine over a store.
func NewEngine(store *Store, hooks Hooks) *Engine {
	base, cancel := context.WithCancelCause(context.Background())
	return &Engine{store: store, hooks: hooks, now: time.Now, base: base, cancel: cancel, turns: map[string]*running{}}
}

// Store is where the engine keeps its chats.
func (e *Engine) Store() *Store { return e.store }

// Busy is how many turns are in progress.
func (e *Engine) Busy() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.turns)
}

// Close stops every turn in progress and waits for each to save what it
// had. Nothing can be started afterwards.
func (e *Engine) Close() {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	e.cancel(errStopped)
	e.wg.Wait()
}

// Prepared is a turn ready to run: Start asks its caller for one once the
// chat is known to be free, with the history the model will read.
type Prepared struct {
	Turn Turn
	// Done, when set, is called once the turn has ended and its closing
	// message is saved.
	Done func(Outcome)
}

// Start saves the user's message and starts the model's answer, which
// carries on after Start returns: progress and the end of the turn are
// reported through the hooks. prepare builds the turn from the history
// (the new message last); an error from it leaves the chat untouched, so
// a chat with no model to answer keeps nothing of the attempt.
func (e *Engine) Start(ref ChatRef, text string, prepare func(history []core.ChatMessage) (Prepared, error)) (*core.ChatFile, error) {
	id, err := ref.FileID()
	if err != nil {
		return nil, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, core.Errorf(core.ErrInvalid, "a message needs some text")
	}
	turn := &running{state: ChatTurn{StartedAt: e.now().UTC()}}
	e.mu.Lock()
	switch {
	case e.closed:
		e.mu.Unlock()
		return nil, core.Errorf(core.ErrUnavailable, "this vault is closing")
	case e.turns[id] != nil:
		e.mu.Unlock()
		return nil, core.Errorf(core.ErrConflict, "this chat is still answering; stop it or wait for it to finish")
	}
	e.turns[id] = turn
	e.mu.Unlock()
	release := func() {
		e.mu.Lock()
		delete(e.turns, id)
		e.mu.Unlock()
	}

	file, err := e.store.Load(ref)
	if err != nil {
		release()
		return nil, err
	}
	message := core.ChatMessage{ID: uuid.NewString(), Role: core.RoleUser, Content: text, Timestamp: e.now().UTC()}
	prepared, err := prepare(append(file.Messages[:len(file.Messages):len(file.Messages)], message))
	if err != nil {
		release()
		return nil, err
	}
	file, err = e.store.Append(ref, message)
	if err != nil {
		release()
		return nil, err
	}

	ctx, cancel := context.WithCancelCause(e.base)
	ctx, cancelTimeout := context.WithTimeout(ctx, TurnTimeout)
	prepared.Turn.History = file.Messages
	prepared.Turn.Now = e.now
	prepared.Turn.OnProgress = func(p Progress) { e.progress(ref, turn, p) }
	turn.state.Budget = prepared.Turn.Budget.Tokens

	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		cancelTimeout()
		cancel(nil)
		release()
		return file, nil
	}
	turn.cancel = cancel
	e.wg.Add(1)
	e.mu.Unlock()

	// Said before the turn can end, so no one hears it end and then start.
	e.changed(ref, true)
	go func() {
		defer e.wg.Done()
		defer cancelTimeout()
		defer cancel(nil)
		outcome := Run(ctx, prepared.Turn)
		_, saveErr := e.store.Append(ref, outcome.Message)
		release()
		if saveErr != nil && outcome.Err == nil {
			outcome.Err = saveErr
		}
		if prepared.Done != nil {
			prepared.Done(outcome)
		}
		e.changed(ref, false)
	}()
	return file, nil
}

func (e *Engine) progress(ref ChatRef, turn *running, p Progress) {
	e.mu.Lock()
	state := &turn.state
	if p.Call != state.Call {
		state.Call, state.Text = p.Call, ""
	}
	state.Text += p.Text
	state.Seq, state.Used, state.OverBudget = p.Seq, p.Used, p.Over
	snapshot := *state
	e.mu.Unlock()
	if e.hooks.Progress != nil {
		e.hooks.Progress(ref, snapshot, p.Text)
	}
}

func (e *Engine) changed(ref ChatRef, running bool) {
	if e.hooks.Changed != nil {
		e.hooks.Changed(ref, running)
	}
}

// Turn is the chat's turn in progress, or nil.
func (e *Engine) Turn(ref ChatRef) *ChatTurn {
	id, err := ref.FileID()
	if err != nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	turn := e.turns[id]
	if turn == nil {
		return nil
	}
	state := turn.state
	return &state
}

// Stop ends the chat's turn, reporting whether one was running. The turn
// closes with a "stopped" notice and keeps what had been written; output
// already generated is paid for, nothing further is.
func (e *Engine) Stop(ref ChatRef) bool {
	id, err := ref.FileID()
	if err != nil {
		return false
	}
	e.mu.Lock()
	turn := e.turns[id]
	e.mu.Unlock()
	if turn == nil || turn.cancel == nil {
		return false
	}
	turn.cancel(errStopped)
	return true
}

// Clear empties a chat's history. A chat that is answering is refused:
// its reply would land in the emptied chat.
func (e *Engine) Clear(ref ChatRef) error {
	if e.Turn(ref) != nil {
		return core.Errorf(core.ErrConflict, "this chat is still answering; stop it before clearing it")
	}
	if err := e.store.Clear(ref); err != nil {
		return err
	}
	e.changed(ref, false)
	return nil
}

// SetBookmark marks a message as one to come back to, or unmarks it.
func (e *Engine) SetBookmark(ref ChatRef, messageID string, bookmarked bool) (*core.ChatFile, error) {
	file, err := e.store.Update(ref, func(file *core.ChatFile) error {
		message := findMessage(file, messageID)
		if message == nil {
			return core.Errorf(core.ErrNotFound, "no message with id %q in this chat", messageID)
		}
		if message.Bookmarked == bookmarked {
			return ErrUnchanged
		}
		message.Bookmarked = bookmarked
		return nil
	})
	if err != nil {
		return nil, err
	}
	e.changed(ref, e.Turn(ref) != nil)
	return file, nil
}

func findMessage(file *core.ChatFile, id string) *core.ChatMessage {
	for i := range file.Messages {
		if file.Messages[i].ID == id {
			return &file.Messages[i]
		}
	}
	return nil
}
