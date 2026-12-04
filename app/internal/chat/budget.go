package chat

import (
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// A thinking model can spend a whole fixed output cap thinking and come
// back with nothing, so a chat turn runs against the user's budget
// instead: thinking, text and tool calls across every call in the turn.
//
//   - hard: each call may generate what is left of the budget; reaching
//     it cuts the reply off with a notice.
//   - warn: calls run up to llm.MaxChatOutputTokens; passing the budget is
//     reported as it happens (the user can press Stop) and noted on the
//     reply.
//   - off: calls run up to llm.MaxChatOutputTokens, and nothing is said.

// Budget is a turn's output budget. The zero value is no budget at all:
// each call gets the provider's default cap (what an agent's turn wants).
type Budget struct {
	Mode   llm.BudgetMode
	Tokens int
}

// BudgetOf is the chat budget the AI's settings ask for.
func BudgetOf(config llm.LLMConfig) Budget {
	return Budget{Mode: config.ChatBudgetMode, Tokens: config.ChatBudgetTokens}
}

// ProgressInterval is the least time between two reports of a reply in
// progress. Passing the budget and finishing a call are reported at once.
const ProgressInterval = time.Second

// Progress is a turn so far.
type Progress struct {
	// Seq numbers the turn's reports from 1, so a listener that missed
	// one knows to ask for the whole state.
	Seq int
	// Call numbers the turn's calls to the provider from 1. Text belongs
	// to one call: a new call starts a new text.
	Call int
	// Text is the visible text added since the last report.
	Text string
	// Used is the output so far, in tokens; a call in flight is estimated.
	Used   int
	Budget int
	// Over is true once a warn budget has been passed.
	Over bool
}

// meter follows one turn's output against its budget, and says how far
// the turn has got. All of it runs on the turn's goroutine (a provider
// calls OnDelta from inside Complete), so it needs no lock.
type meter struct {
	budget Budget
	used   int // output tokens of the calls that have finished
	report func(Progress)
	now    func() time.Time

	seq, call  int
	text       strings.Builder // the call in flight's visible text
	sent       int             // how much of text has been reported
	lastReport time.Time
	lastOver   bool
}

func newMeter(budget Budget, report func(Progress), now func() time.Time) *meter {
	if now == nil {
		now = time.Now
	}
	return &meter{budget: budget, report: report, now: now}
}

// maxTokens is the next call's output cap; 0 leaves the provider's own.
func (m *meter) maxTokens() int {
	switch m.budget.Mode {
	case "":
		return 0
	case llm.BudgetHard:
		return m.budget.Tokens - m.used
	}
	return llm.MaxChatOutputTokens
}

// exhausted reports whether a hard budget has nothing left for a call.
func (m *meter) exhausted() bool {
	return m.budget.Mode == llm.BudgetHard && m.used >= m.budget.Tokens
}

func (m *meter) overAt(used int) bool {
	return m.budget.Mode == llm.BudgetWarn && used > m.budget.Tokens
}

// callStarted begins a call: its text starts empty.
func (m *meter) callStarted() {
	m.call++
	m.text.Reset()
	m.sent = 0
}

// streamed takes a piece of the call in flight.
func (m *meter) streamed(delta llm.Delta) {
	m.text.WriteString(delta.Text)
	m.publish(m.used+delta.OutputTokens, false)
}

// callFinished adds a finished call's real output to the turn.
func (m *meter) callFinished(usage *llm.Usage) {
	if usage != nil {
		m.used += usage.CompletionTokens
	}
	m.publish(m.used, true)
}

// partial is the visible text of the call in flight: what a turn that is
// stopped part-way keeps.
func (m *meter) partial() string { return m.text.String() }

func (m *meter) publish(used int, force bool) {
	if m.report == nil {
		return
	}
	over := m.overAt(used)
	if !force && over == m.lastOver && m.now().Sub(m.lastReport) < ProgressInterval {
		return
	}
	m.lastReport, m.lastOver = m.now(), over
	text := m.text.String()
	m.seq++
	m.report(Progress{Seq: m.seq, Call: m.call, Text: text[m.sent:], Used: used, Budget: m.budget.Tokens, Over: over})
	m.sent = len(text)
}

// notice is a notice carrying the turn's budget and what it used.
func (m *meter) notice(code string) *core.ChatNotice {
	return &core.ChatNotice{Code: code, Budget: m.budget.Tokens, Used: m.used}
}

// overNotice is the note on a reply that finished past a warn budget, or
// nil.
func (m *meter) overNotice() *core.ChatNotice {
	if !m.overAt(m.used) {
		return nil
	}
	return m.notice(core.ChatNoticeOverBudget)
}

// cutOffNotice explains a reply that hit its call's output cap: under a
// hard budget the cap was the budget, otherwise the ceiling.
func (m *meter) cutOffNotice() *core.ChatNotice {
	if m.budget.Mode == llm.BudgetHard {
		return m.notice(core.ChatNoticeBudgetReached)
	}
	return m.notice(core.ChatNoticeCutOff)
}
