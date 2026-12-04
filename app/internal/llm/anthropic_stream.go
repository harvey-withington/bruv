package llm

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
)

// anthropicStreamEvent is the union of the stream events acted on; each
// event uses the fields its type needs.
type anthropicStreamEvent struct {
	Type         string           `json:"type"`
	Index        int              `json:"index"`
	Message      anthropicMessage `json:"message"`       // message_start
	ContentBlock anthropicBlock   `json:"content_block"` // content_block_start
	Delta        struct {
		Type        string `json:"type"`
		Text        string `json:"text"`         // text_delta
		PartialJSON string `json:"partial_json"` // input_json_delta
		StopReason  string `json:"stop_reason"`  // message_delta
	} `json:"delta"`
	Usage anthropicUsage `json:"usage"` // message_delta, cumulative
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// streamBlock is a content block being put together from deltas.
type streamBlock struct {
	block anthropicBlock
	text  strings.Builder
	input strings.Builder // a tool call's input JSON, in fragments
}

// readAnthropicStream assembles a server-sent-event stream into the
// message a call without streaming would have returned, telling onDelta
// of the visible text and tool input as they arrive.
func readAnthropicStream(r io.Reader, onDelta func(Delta)) (*anthropicMessage, error) {
	msg := &anthropicMessage{}
	var blocks []*streamBlock
	streamed := 0 // characters of text and tool input so far
	finished := false

	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for lines.Scan() {
		// "event:" lines repeat the type the data carries; blank lines
		// and ":" comments (keep-alives) carry nothing.
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		var ev anthropicStreamEvent
		if err := json.Unmarshal([]byte(strings.TrimSpace(data)), &ev); err != nil {
			return nil, &Error{Provider: Anthropic, Kind: ErrMalformed, Message: "a stream event isn't JSON", Err: err}
		}
		switch ev.Type {
		case "message_start":
			msg.Model = ev.Message.Model
			msg.Usage = ev.Message.Usage
		case "content_block_start":
			if ev.Index < 0 {
				return nil, malformed(Anthropic, "a content block has the index %d", ev.Index)
			}
			for len(blocks) <= ev.Index {
				blocks = append(blocks, &streamBlock{})
			}
			blocks[ev.Index].block = ev.ContentBlock
		case "content_block_delta":
			if ev.Index < 0 || ev.Index >= len(blocks) {
				return nil, malformed(Anthropic, "a delta names content block %d, which never started", ev.Index)
			}
			delta := Delta{}
			switch ev.Delta.Type {
			case "text_delta":
				blocks[ev.Index].text.WriteString(ev.Delta.Text)
				streamed += len(ev.Delta.Text)
				delta.Text = ev.Delta.Text
			case "input_json_delta":
				blocks[ev.Index].input.WriteString(ev.Delta.PartialJSON)
				streamed += len(ev.Delta.PartialJSON)
			default:
				continue // thinking and signature deltas: hidden, not counted
			}
			if onDelta != nil {
				delta.OutputTokens = streamed / 4
				onDelta(delta)
			}
		case "message_delta":
			msg.StopReason = ev.Delta.StopReason
			msg.Usage = laterUsage(msg.Usage, ev.Usage)
		case "message_stop":
			finished = true
		case "error":
			return nil, anthropicStreamError(ev.Error.Type, ev.Error.Message)
		}
	}
	if err := lines.Err(); err != nil {
		return nil, &Error{Provider: Anthropic, Kind: ErrNetwork, Message: "the stream broke off", Err: err}
	}
	if !finished {
		return nil, &Error{Provider: Anthropic, Kind: ErrNetwork, Message: "the stream ended before the message did"}
	}

	for _, b := range blocks {
		block := b.block
		switch block.Type {
		case "text":
			block.Text += b.text.String()
		case "tool_use":
			if b.input.Len() > 0 {
				var input map[string]any
				if err := json.Unmarshal([]byte(b.input.String()), &input); err != nil {
					// Cut off part-way by the output cap: the call never
					// arrived whole, so it is dropped rather than run
					// with half its input. Anywhere else the answer is
					// simply wrong.
					if anthropicStopReason(msg.StopReason) == StopMaxTokens {
						continue
					}
					return nil, &Error{Provider: Anthropic, Kind: ErrMalformed, Message: "the arguments of the tool call " + block.Name + " aren't JSON", Err: err}
				}
				block.Input = input
			}
			if block.Input == nil {
				block.Input = map[string]any{}
			}
		}
		msg.Content = append(msg.Content, block)
	}
	return msg, nil
}

// laterUsage is a message's usage after a message_delta, whose counts
// are cumulative and may leave out what hasn't changed.
func laterUsage(usage, later anthropicUsage) anthropicUsage {
	if later.OutputTokens > 0 {
		usage.OutputTokens = later.OutputTokens
	}
	if later.InputTokens > 0 {
		usage.InputTokens = later.InputTokens
	}
	if later.CacheCreationInputTokens > 0 {
		usage.CacheCreationInputTokens = later.CacheCreationInputTokens
	}
	if later.CacheReadInputTokens > 0 {
		usage.CacheReadInputTokens = later.CacheReadInputTokens
	}
	return usage
}

// anthropicStreamError is a failure reported inside a stream, where
// there is no status to read it from.
func anthropicStreamError(kind, message string) *Error {
	e := &Error{Provider: Anthropic, Message: truncate(message, maxErrorText)}
	switch kind {
	case "overloaded_error":
		e.Kind, e.Status = ErrOverloaded, 529
	case "rate_limit_error":
		e.Kind, e.Status = ErrRateLimit, 429
	case "authentication_error", "permission_error":
		e.Kind = ErrAuth
	case "invalid_request_error":
		e.Kind = ErrBadRequest
	default:
		e.Kind = ErrServer
	}
	if e.Message == "" {
		e.Message = kind
	}
	return e
}
