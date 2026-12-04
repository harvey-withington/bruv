package llm

// ChatEngine names what answers a chat.
type ChatEngine string

const (
	// EngineBuiltin is BRUV's own chat engine (internal/chat): the
	// default, and the only one this build has.
	EngineBuiltin ChatEngine = "builtin"
	// EngineUncli is the UNCLI engine BRUV 1.0 could be switched to. It
	// is read so a later build can honour it; nothing here runs it.
	EngineUncli ChatEngine = "uncli"
)

// ChatEngine is the engine llm_config.json asks chats to be answered
// with ("chat_engine"): built-in unless the file names another this
// build knows of. The setting has no editor yet; saving the config keeps
// whatever the file holds.
func (s *Service) ChatEngine() ChatEngine {
	s.mu.Lock()
	defer s.mu.Unlock()
	var stored struct {
		ChatEngine ChatEngine `json:"chat_engine"`
	}
	if _, err := readJSON(s.configPath, &stored); err != nil || stored.ChatEngine != EngineUncli {
		return EngineBuiltin
	}
	return EngineUncli
}
