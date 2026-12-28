package app

import (
	"log/slog"
	"net"
	"sync"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// The UNCLI this machine runs (internal/uncliengine, decision 0011), for
// the devices that chat through it: the desktop window always (through
// the bridge), and others when the AI settings say chats run on it
// (LLMConfig.ChatEngine), a phone or a browser, which have no CLI of
// their own. Their sessions are this service's to know, and their board
// tools are this server's, reached over loopback with a device of its own.

// uncliTokenFile keeps the token of the device the CLIs reach the board
// tools with, in the server's zone, so restarts don't pile up devices.
const uncliTokenFile = "uncli-token.txt"

// uncliDevice is that device's name, in the paired devices' list.
const uncliDevice = "CLI chats"

// uncliHost is the service's hold on the UNCLI it was given (UseUncli).
type uncliHost struct {
	engine *uncliengine.Engine
	chats  *uncliengine.Chats

	// enrolling serialises enrolling the CLIs' device.
	enrolling sync.Mutex
}

// UseUncli gives the service the UNCLI this machine runs, so devices
// without one of their own can chat through it, when the settings say.
func (s *Service) UseUncli(engine *uncliengine.Engine) error {
	path, err := s.data.Server("uncli_chats.json")
	if err != nil {
		return err
	}
	s.uncli.Store(&uncliHost{engine: engine, chats: uncliengine.OpenChats(path)})
	return nil
}

func (s *Service) uncliHost() *uncliHost { return s.uncli.Load() }

// UncliShared says whether devices other than the window may chat through
// this machine's UNCLI: it runs, and the AI settings say chats run on it.
func (s *Service) UncliShared() bool {
	h := s.uncliHost()
	return h != nil && h.engine.Status().Ready && s.llm.ChatEngine() == llm.EngineUncli
}

// CarryOnUncliChats carries on the CLI chats that the last restart cut
// off, when the AI settings say so for this server's, or window does for
// the desktop window's own: UNCLI carries on all of them or none. Called
// once the server is reached, since their CLIs connect to its board tools.
func (s *Service) CarryOnUncliChats(window bool) {
	h := s.uncliHost()
	if h == nil {
		return
	}
	config, err := s.llm.Config()
	if err != nil {
		slog.Warn("uncli: chats cut off by the restart aren't carried on", "error", err)
		return
	}
	if window || (config.ChatEngine == llm.EngineUncli && config.UncliCarryOn) {
		h.engine.ResumeCutOff()
	}
}

// UncliOwns says whether a session is one this service recorded, a chat
// some device made through the server API (UpdateUncliChat), or one it
// made itself for an agent's run (agent_cli.go); the desktop window's own
// are the bridge's.
func (s *Service) UncliOwns(session string) bool {
	h := s.uncliHost()
	if h == nil {
		return false
	}
	if _, _, ok := h.chats.Find(session); ok {
		return true
	}
	meta, ok := uncliengine.ParseSessionMeta(h.engine.SessionMeta(session))
	return ok && meta.Kind == uncliengine.KindAgent
}

// uncliChat is the chat a session is: from the record, or, for one whose
// record isn't made yet (its first start), from what the page said.
func (s *Service) uncliChat(session string) (uncliengine.ChatMeta, bool) {
	h := s.uncliHost()
	if h == nil {
		return uncliengine.ChatMeta{}, false
	}
	meta, _, ok := h.chats.Find(session)
	if !ok {
		meta = h.engine.SessionMeta(session)
	}
	return uncliengine.ParseSessionMeta(meta)
}

// UncliServers gives a session its chat's board tools on this server;
// none for a session that is no chat's, or when they can't be reached.
func (s *Service) UncliServers(session string) map[string]uncliengine.MCPServer {
	meta, ok := s.uncliChat(session)
	if !ok {
		return nil
	}
	base, ok := s.loopback()
	if !ok {
		return nil
	}
	token, err := s.uncliToken()
	if err != nil {
		return nil
	}
	return meta.Board(base+meta.ToolsPath(), token)
}

// UncliDecide is BRUV's word on a call of a session's board tools, given
// in process: the chat's mode says (CLIChat.Decide). One that can't be had
// refuses the call.
func (s *Service) UncliDecide(call uncliengine.ToolCall) uncliengine.Decision {
	meta, ok := s.uncliChat(call.Session)
	if !ok {
		return uncliengine.Decision{Decision: uncliengine.DecisionDeny, Reason: "BRUV doesn't know which chat this is, so it changed nothing."}
	}
	c, err := s.CLIChat(meta.Repo, meta.Kind, meta.ID)
	if err != nil {
		return uncliengine.Decision{Decision: uncliengine.DecisionDeny, Reason: "BRUV couldn't open this chat, so it changed nothing: " + err.Error()}
	}
	d := c.Decide(llm.ToolCall{Name: call.Tool, Arguments: call.Args})
	return uncliengine.Decision{Decision: d.Decision, Reason: d.Reason, Title: d.Title, Detail: d.Detail}
}

// loopback is this server's own address, for its CLIs on this machine:
// the one it listens on, or loopback when that is every address.
func (s *Service) loopback() (string, bool) {
	addr := s.listen.Load()
	if addr == nil {
		return "", false
	}
	host, port, err := net.SplitHostPort(*addr)
	if err != nil {
		return "", false
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port), true
}

// uncliToken is the token of the device the CLIs reach the board tools
// with, enrolled the first time it is needed, and again if it was revoked.
func (s *Service) uncliToken() (string, error) {
	h := s.uncliHost()
	if h == nil {
		return "", core.Errorf(core.ErrUnavailable, "this server runs no UNCLI")
	}
	h.enrolling.Lock()
	defer h.enrolling.Unlock()
	path, err := s.data.Server(uncliTokenFile)
	if err != nil {
		return "", err
	}
	return s.Devices().SelfEnrol(path, uncliDevice)
}
