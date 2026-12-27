package llm

import "strings"

// ChatEngine names what answers a chat.
type ChatEngine string

const (
	// EngineBuiltin is BRUV's own chat engine (internal/chat): the
	// default.
	EngineBuiltin ChatEngine = "builtin"
	// EngineUncli is a CLI driven through UNCLI (decision 0011). A device
	// with a UNCLI of its own chooses it for itself
	// (settings.UIPreferences); the server's setting (LLMConfig, BRUV
	// 1.0's key) is for devices without one, through the server's.
	EngineUncli ChatEngine = "uncli"
	// EngineServer is a desktop app's choice of the UNCLI of the server
	// its window shows, as a phone's or a browser's chats are, when that
	// server's settings share it. Only a device chooses it
	// (settings.UIPreferences): a server's own setting is builtin or uncli.
	EngineServer ChatEngine = "server"
)

// ChatEngine is what chats run on for devices without a UNCLI of their
// own (LLMConfig.ChatEngine); built-in when the settings can't be read.
func (s *Service) ChatEngine() ChatEngine {
	config, err := s.Config()
	if err != nil {
		return EngineBuiltin
	}
	return config.ChatEngine
}

// UncliRunsOn is the CLI and model new UNCLI chats open on; blank: UNCLI's
// default, and the CLI's own model.
type UncliRunsOn struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

func (r UncliRunsOn) tidy() UncliRunsOn {
	return UncliRunsOn{Provider: strings.TrimSpace(r.Provider), Model: strings.TrimSpace(r.Model)}
}
