package llm

import (
	"regexp"
	"strings"
)

// The built-in keyword lists of the complexity score. A router's own
// lists replace them.
var (
	DefaultReasoningKeywords = []string{
		"plan", "design", "why", "compare", "analyse", "analyze", "strategy",
		"refactor", "debug", "architect", "evaluate", "trade-off", "tradeoff",
	}
	DefaultLightKeywords = []string{
		"rename", "typo", "tag", "title", "shorten", "one line", "translate",
	}
)

// The scores at which a request becomes medium and high, unless a router
// sets its own.
const (
	DefaultMediumThreshold = 30
	DefaultHighThreshold   = 60
)

// RouteRequest is what a router sees of an AI turn.
type RouteRequest struct {
	Task        Task
	UserMessage string
	// ContextTokens estimates the system prompt and history.
	ContextTokens int
	ToolsOffered  bool
}

// RouteSignal is one contribution to a complexity score, reported so the
// user can see why a request scored what it did.
type RouteSignal struct {
	// Key is a stable name the UI words: message_long, message_medium,
	// context_large, context_medium, task_agent, task_project, tools,
	// reasoning_keyword, several_asks, light_keyword.
	Key string `json:"key"`
	// Points may be negative.
	Points int `json:"points"`
	// Detail is what matched, when something did: the keywords.
	Detail string `json:"detail,omitempty"`
}

// RouteAssessment is the complexity score of one request.
type RouteAssessment struct {
	Score         int            `json:"score"` // 0 to 100
	Band          ComplexityBand `json:"band"`
	Signals       []RouteSignal  `json:"signals"`
	MessageTokens int            `json:"message_tokens"`
}

// numberedLine matches a line that starts "1." or "2)".
var numberedLine = regexp.MustCompile(`(?m)^\s*\d+[.)]\s+\S`)

// Assess scores a request with a router's keyword lists and thresholds.
// The same request always scores the same.
func Assess(req RouteRequest, router LLMRouter) RouteAssessment {
	tokens := EstimateTokens(req.UserMessage)
	lower := strings.ToLower(req.UserMessage)
	signals := []RouteSignal{}
	add := func(key string, points int, detail string) {
		signals = append(signals, RouteSignal{Key: key, Points: points, Detail: detail})
	}

	switch {
	case tokens > 1500:
		add("message_long", 30, "")
	case tokens >= 150:
		add("message_medium", 15, "")
	}
	switch {
	case req.ContextTokens > 32000:
		add("context_large", 20, "")
	case req.ContextTokens > 8000:
		add("context_medium", 10, "")
	}
	switch req.Task {
	case TaskAgentRun:
		add("task_agent", 20, "")
	case TaskProjectChat:
		add("task_project", 10, "")
	}
	if req.ToolsOffered {
		add("tools", 10, "")
	}

	// Each distinct reasoning word adds weight, up to two: one "why" is
	// a question; "plan", "design" and "trade-offs" together are a job.
	reasoning := router.ReasoningKeywords
	if reasoning == nil {
		reasoning = DefaultReasoningKeywords
	}
	if found := matchedKeywords(lower, reasoning, 2); len(found) > 0 {
		add("reasoning_keyword", 15*len(found), strings.Join(found, ", "))
	}

	if strings.Count(req.UserMessage, "?") >= 2 || len(numberedLine.FindAllString(req.UserMessage, 2)) >= 2 {
		add("several_asks", 10, "")
	}

	light := router.LightKeywords
	if light == nil {
		light = DefaultLightKeywords
	}
	if found := matchedKeywords(lower, light, 1); len(found) > 0 {
		add("light_keyword", -10, found[0])
	}

	score := 0
	for _, signal := range signals {
		score += signal.Points
	}
	score = min(max(score, 0), 100)
	return RouteAssessment{Score: score, Band: bandFor(score, router.Thresholds), Signals: signals, MessageTokens: tokens}
}

func bandFor(score int, thresholds ComplexityThresholds) ComplexityBand {
	medium, high := thresholds.Medium, thresholds.High
	if medium <= 0 {
		medium = DefaultMediumThreshold
	}
	if high <= 0 {
		high = DefaultHighThreshold
	}
	switch {
	case score >= high:
		return BandHigh
	case score >= medium:
		return BandMedium
	}
	return BandLow
}

// matchedKeywords is up to limit of the keywords found in text (already
// lower case) as words.
func matchedKeywords(text string, keywords []string, limit int) []string {
	var found []string
	for _, keyword := range keywords {
		word := strings.ToLower(strings.TrimSpace(keyword))
		if word != "" && containsWord(text, word) {
			found = append(found, keyword)
			if len(found) == limit {
				break
			}
		}
	}
	return found
}

// inflections are the endings a keyword may carry and still be itself:
// "plans", "planning", "debugged".
var inflections = []string{"", "s", "es", "d", "ed", "ing", "ning", "ned", "ging", "ged", "ting", "ted"}

// containsWord reports whether text holds word as a word: it starts at a
// boundary ("tag" isn't in "stage") and ends at one, give or take an
// inflection.
func containsWord(text, word string) bool {
	for from := 0; ; {
		at := strings.Index(text[from:], word)
		if at < 0 {
			return false
		}
		start := from + at
		end := start + len(word)
		if isBoundary(text, start-1) {
			for _, suffix := range inflections {
				if strings.HasPrefix(text[end:], suffix) && isBoundary(text, end+len(suffix)) {
					return true
				}
			}
		}
		from = start + 1
	}
}

func isBoundary(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return true
	}
	c := text[i]
	return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_')
}
