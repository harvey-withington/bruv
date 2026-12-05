package mcp

import (
	"errors"

	"github.com/harvey-withington/bruv-2.0/app/internal/agent"
	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// Agent tools: read, set up and start a card's agent. Reading and
// setting up are the same two calls whoever asks (an MCP client, a chat),
// so every surface checks, schedules and reports alike.

func getCardAgent(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	return v.DescribeAgent(cardID)
}

func configureCardAgent(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	settings := map[string]any{}
	for key, value := range a {
		if key != "card_id" {
			settings[key] = value
		}
	}
	return v.ConfigureAgent(cardID, settings)
}

func runCardAgent(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	if err := v.CreateAgentRun(cardID); err != nil {
		return nil, err
	}
	return map[string]any{
		"card_id": cardID, "started": true,
		"note": "The run is asynchronous; call get_card_agent shortly to see its result in recent_runs.",
	}, nil
}

// agentConfigProperties is the settings configure_card_agent takes: the
// agent's own JSON names, so what get_card_agent shows is what is set.
func agentConfigProperties() map[string]any {
	const read = "get_card_agent"
	return map[string]any{
		"card_id":  str("The id of the card whose agent to configure."),
		"enabled":  map[string]any{"type": "boolean", "description": "Whether the agent runs. Enabling requires a goal."},
		"goal":     str("The agent's full instruction for every run — this REPLACES the whole goal, so include everything to keep. Be specific about what to check, what to write, and when to notify."),
		"schedule": str(agent.ScheduleSyntax),
		"allowed_tools": strs("Tool ids the agent may call (" + read + " options.tools lists them). " +
			"Grant every tool the goal needs — an agent can use ONLY these, and an empty array means no tools (it can then only reply in text)."),
		"notify_on": map[string]any{
			"type": "array", "items": map[string]any{"type": "string", "enum": []any{"success", "failure"}},
			"description": "When to notify the user after a run.",
		},
		"notify_channel": map[string]any{
			"type": "array", "items": map[string]any{"type": "string", "enum": []any{"system", "email", "webhook"}},
			"description": "Extra notification channels; in-app is always on.",
		},
		"llm":                   str("Model or router to run on: a `ref` from " + read + " options.llm ('model:<id>' or 'router:<id>'). Empty string = whatever the user assigned to agent runs."),
		"timezone":              str("IANA timezone for cron schedules and the active window, e.g. 'Australia/Brisbane'. Empty = server local time."),
		"start_date":            str("Don't run before this time (RFC 3339; zone-less times and dates are the BRUV server's local time). Empty string clears it."),
		"end_date":              str("Disable the agent after this time (same formats as start_date). Empty string clears it."),
		"active_window_start":   str("Only run from this time of day, HH:MM 24-hour. Set with active_window_end; empty strings for both clear it."),
		"active_window_end":     str("Only run until this time of day, HH:MM 24-hour."),
		"one_shot":              map[string]any{"type": "boolean", "description": "Run once at the next scheduled time, then stop."},
		"next_run_at":           str("Pin the next run to an exact time (RFC 3339, or zone-less in the server's local time) instead of the schedule's next slot."),
		"max_turns":             integer("Model turns per run (each = one response plus its tool calls), up to 100. 0 = default (25). A run that hits it is marked failed."),
		"max_tokens_budget":     integer("Token cap per run. 0 = default (50000). A run that hits it is marked failed."),
		"cost_budget_usd":       map[string]any{"type": "number", "description": "Total spend cap in USD; the agent is disabled when reached. 0 = no cap."},
		"min_interval_minutes":  integer("Minimum minutes between runs. 0 = default (5)."),
		"max_retries":           integer("Retries after a failed run, 0–10. 0 = no retry."),
		"retry_backoff_minutes": integer("Minutes to wait before a retry. 0 = default (5)."),
	}
}

func agentDefinitions(board string) []Tool {
	cardID := str("The card's id.")
	return []Tool{
		{
			Name: "get_card_agent",
			Description: "Read the autonomous agent of a card in " + board + ": its full config (complete goal, schedule, tools, model, limits), " +
				"its last few runs (status, summary, error), and `options` — the valid tool ids, models/routers, notification values " +
				"and schedule syntax. Call before changing an agent and after running it.",
			InputSchema: object(map[string]any{"card_id": cardID}, "card_id"),
		},
		{
			Name: "configure_card_agent",
			Description: "Set up or change the autonomous agent of a card in " + board + ". Only the fields you pass change — call get_card_agent " +
				"first to read the full current config (including the complete goal) and the valid option values, and again " +
				"afterwards to check the result. A working agent needs enabled=true, a specific goal, and a schedule (or a manual run). " +
				"The result lists warnings for anything that would stop it running.",
			InputSchema: object(agentConfigProperties(), "card_id"),
		},
		{
			Name: "run_card_agent",
			Description: "Start a run of the agent of a card in " + board + " now, whatever its schedule says. The agent must be enabled and have a goal. " +
				"The run is asynchronous and may act outside the board through the agent's own tools (the web, notifications); " +
				"read its result with get_card_agent.",
			InputSchema: object(map[string]any{"card_id": cardID}, "card_id"),
		},
	}
}
