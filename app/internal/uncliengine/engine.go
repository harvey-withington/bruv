// Package uncliengine runs BRUV's own UNCLI (UNCLI's decision 0027): the
// chat engine that drives a CLI on the user's own machine (Claude Code
// and the like) for card and project chats, beside BRUV's built-in one.
// The desktop app's server starts one, and the transport mounts its
// handler at /uncli/ behind BRUV's sign-in (internal/remote/uncli.go);
// the pages show UNCLI's <uncli-chat> element on it (decision 0011).
// It is the only package that imports UNCLI.
package uncliengine

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"github.com/harvey-withington/uncli/app/uncli"
)

// Why the engine isn't running (Status.Reason).
const (
	// ReasonServiceAccount: the program runs as one of Windows' service
	// accounts, which UNCLI refuses: its CLIs would run tools as it.
	ReasonServiceAccount = "service_account"
	// ReasonFailed: it couldn't start (Status.Detail says why).
	ReasonFailed = "failed"
)

// Status is whether the engine runs, and why not.
type Status struct {
	Ready  bool   `json:"ready"`
	Reason string `json:"reason,omitempty"`
	// Account is the service account, with ReasonServiceAccount.
	Account string `json:"account,omitempty"`
	// Detail is the error, with ReasonFailed.
	Detail string `json:"detail,omitempty"`
}

// Options are how BRUV runs its UNCLI.
type Options struct {
	// DataDir holds everything it keeps, the CLIs' own sign-in included:
	// BRUV's data folder's uncli, never the user's own UNCLI's.
	DataDir string
	// Computer is what UNCLI's setup steps call the computer it runs on: a
	// page may be open on another.
	Computer string
	// Origins are the pages, other than the server's own, that may use it:
	// the desktop window's.
	Origins []string
	// MCPServers gives a session BRUV's board tools, by name, each time
	// its CLI starts; nil gives none.
	MCPServers func(session string) map[string]MCPServer
	// Decide is BRUV's word on each call of those servers' tools.
	Decide func(ToolCall) Decision
	// Waiting is told each time a session starts waiting on the user (an
	// approval card, a question), with what it asks; nil: not told.
	Waiting func(session, what string)
}

// Engine is BRUV's UNCLI. One that couldn't start still says why, so the
// chat can say so and keep to BRUV's own engine.
type Engine struct {
	core   *uncli.Core
	status Status
}

// RunHook answers a CLI's hook and exits, when the program was started
// for one (Options.Hooks in UNCLI); otherwise it returns at once. Call it
// first thing in main.
func RunHook() { uncli.RunHook() }

// Start runs the engine. It never fails: one that can't run says why in
// its Status.
func Start(o Options) *Engine {
	e := &Engine{}
	if err := os.MkdirAll(o.DataDir, 0o700); err != nil {
		e.status = Status{Reason: ReasonFailed, Detail: err.Error()}
		return e
	}
	core, err := uncli.Start(uncli.Options{
		DataDir:         o.DataDir,
		Origins:         o.Origins,
		AllowOrigin:     sameHost,
		Name:            "BRUV",
		ComputerName:    o.Computer,
		Hooks:           true,
		MCPServers:      mcpServers(o.MCPServers),
		HostToolPolicy:  hostToolPolicy(o.Decide),
		OnNeedsApproval: waiting(o.Waiting),
	})
	var account *uncli.ServiceAccountError
	switch {
	case errors.As(err, &account):
		slog.Warn("uncli: not started, the program runs as a service account", "account", account.Account)
		e.status = Status{Reason: ReasonServiceAccount, Account: account.Account}
	case err != nil:
		slog.Warn("uncli: not started", "error", err)
		e.status = Status{Reason: ReasonFailed, Detail: err.Error()}
	default:
		slog.Info("uncli: started", "data", o.DataDir)
		e.core, e.status = core, Status{Ready: true}
	}
	return e
}

// sameHost admits a page the server itself served, whatever name it was
// reached by (an address, a tailnet name): its origin's host is the
// request's own.
func sameHost(origin string, r *http.Request) bool {
	u, err := url.Parse(origin)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host == r.Host
}

// Status says whether it runs, and why not.
func (e *Engine) Status() Status {
	if e == nil {
		return Status{Reason: ReasonFailed, Detail: "not started"}
	}
	return e.status
}

// Handler serves UNCLI, for mounting under /uncli/ (prefix stripped)
// behind BRUV's sign-in; nil when it isn't running.
func (e *Engine) Handler() http.Handler {
	if e == nil || e.core == nil {
		return nil
	}
	return e.core.Handler()
}

// Close stops it, and the CLIs it runs.
func (e *Engine) Close() {
	if e != nil && e.core != nil {
		e.core.Close()
	}
}
