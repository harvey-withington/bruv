// Package blockvalue normalises the values written to a card's blocks.
//
// Callers that are not the block editor (models, importers, MCP clients)
// send numbers as strings, booleans as "yes"/"no", checklists as
// newline-separated strings; coercion turns all of that into the shape
// each block type stores, so the block renderer doesn't have to defend
// against it.
package blockvalue

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Coerce turns val into the shape blocks of blockType store. Types whose
// value is a plain string pass through.
func Coerce(blockType string, val any) any {
	switch blockType {
	case core.BlockChecklist:
		return coerceChecklist(val)
	case core.BlockList:
		return coerceList(val)
	case core.BlockCheckbox:
		return coerceCheckbox(val)
	case core.BlockNumber:
		return coerceNumber(val)
	case core.BlockSlideDeck:
		return coerceSlideDeck(val)
	default:
		// text, select, radio, date, url, image, video — all string, pass through
		return val
	}
}

// CoerceForBlock is the meta-aware variant: given a full block,
// apply the same type coercion AND additional constraints that need the
// block's Meta (select/radio allowed options, rating max). Used when the
// caller has the whole block in hand, such as update_self targeting an
// existing block on the card.
//
// Returns the coerced value and optionally an error describing a
// constraint violation. On a constraint violation we return the coerced
// value anyway (best effort — a bad select value is rendered as plain
// text, not corruption) so callers can still write it if they choose.
func CoerceForBlock(b *core.Block, val any) (any, error) {
	coerced := Coerce(b.Type, val)

	switch b.Type {
	case core.BlockDate:
		// Normalise whatever date/timestamp the LLM sent into a shape
		// the frontend input can render. LLMs produce all sorts of
		// inputs — "2026-04-12", "2026-04-12T01:45:09+07:00", "April 12
		// 2026", "now" — and passing any of those through verbatim to
		// an <input type="date"> leaves the field empty.
		s, ok := coerced.(string)
		if !ok || s == "" {
			return coerced, nil
		}
		format := ""
		if b.Meta != nil {
			format, _ = b.Meta["format"].(string)
		}
		normalised, err := NormaliseDate(s, format)
		if err != nil {
			return coerced, fmt.Errorf("date block: could not parse %q: %v", s, err)
		}
		return normalised, nil

	case core.BlockSelect, core.BlockRadio:
		// If the block has an options list, the value must be one of
		// them. LLMs frequently invent options that aren't configured.
		s, ok := coerced.(string)
		if !ok {
			return coerced, nil
		}
		opts := extractBlockOptions(b.Meta)
		if len(opts) == 0 {
			return coerced, nil // no constraint configured
		}
		for _, o := range opts {
			if o == s {
				return coerced, nil
			}
		}
		return coerced, fmt.Errorf("value %q is not in the allowed options %v", s, opts)

	case core.BlockRating:
		// Clamp to [0, max] where max defaults to 5. Also coerces
		// string → float64 via the existing number path.
		n, ok := coerced.(float64)
		if !ok {
			// Coerce only converts BlockNumber; rating goes
			// through the passthrough branch. Try harder here.
			if parsed := coerceNumber(val); parsed != 0 || val == float64(0) || val == "0" {
				n = parsed
				ok = true
			}
		}
		if !ok {
			return coerced, nil
		}
		maxRating := 5.0
		if b.Meta != nil {
			if m, ok := b.Meta["max"].(float64); ok && m > 0 {
				maxRating = m
			} else if m, ok := b.Meta["max"].(int); ok && m > 0 {
				maxRating = float64(m)
			}
		}
		if n < 0 {
			n = 0
		}
		if n > maxRating {
			n = maxRating
		}
		return n, nil

	case core.BlockProgress:
		// Progress is conceptually 0–100. Same clamping treatment.
		n, ok := coerced.(float64)
		if !ok {
			if parsed := coerceNumber(val); parsed != 0 || val == float64(0) || val == "0" {
				n = parsed
				ok = true
			}
		}
		if !ok {
			return coerced, nil
		}
		if n < 0 {
			n = 0
		}
		if n > 100 {
			n = 100
		}
		return n, nil
	}

	return coerced, nil
}

// NormaliseDate takes an LLM-supplied date/timestamp string and
// returns it in a form the frontend DateBlock can parse:
//
//   - format == "date-time": full ISO 8601 with timezone (RFC 3339)
//   - format == "" or "date": YYYY-MM-DD only
//
// Accepts a wide range of inputs — full RFC 3339, just a date,
// Go's RFC3339Nano, or a Unix-ish "2006-01-02 15:04:05" — and fails
// loudly for anything it can't parse so the caller can surface a
// useful error to the LLM.
func NormaliseDate(raw, format string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	// Try the common formats in order of specificity. time.Parse returns
	// on the first match.
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	// A zone-less date-time is a wall-clock time, so it is read in the
	// server's local zone (as agentsvc's timeArg does), never as UTC.
	var parsed time.Time
	var parseErr error
	for _, layout := range layouts {
		parsed, parseErr = time.ParseInLocation(layout, raw, time.Local)
		if parseErr == nil {
			break
		}
	}
	if parseErr != nil {
		return "", parseErr
	}

	if format == "date-time" {
		return parsed.Format(time.RFC3339), nil
	}
	return parsed.Format("2006-01-02"), nil
}

// extractBlockOptions pulls the string options list out of a block's
// Meta map. Options are stored as []any of strings; this flattens that
// into a plain []string for easy comparison.
func extractBlockOptions(meta map[string]any) []string {
	if meta == nil {
		return nil
	}
	raw, ok := meta["options"].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, o := range raw {
		if s, ok := o.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// coerceCheckbox converts string representations ("true", "yes", "1") to bool.
func coerceCheckbox(val any) bool {
	switch v := val.(type) {
	case bool:
		return v
	case string:
		v = strings.ToLower(strings.TrimSpace(v))
		return v == "true" || v == "yes" || v == "1"
	case float64:
		return v != 0
	default:
		return false
	}
}

// coerceNumber converts string representations to float64.
func coerceNumber(val any) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}
