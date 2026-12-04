package mcp

import (
	"fmt"
	"strings"
	"time"
)

// localDueDateLayouts are the date-times without a zone a due date may
// arrive as ("2026-10-04T14:35"). They are wall-clock times, so they are
// read in the server's own zone.
var localDueDateLayouts = []string{
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
}

// parseDueDate reads a due date: RFC 3339, YYYY-MM-DD (midnight UTC, as
// cards have always stored it), or a date-time without a zone, in local
// time. Anything else ("next friday") is an error, never a zero date.
func parseDueDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return t, nil
	}
	for _, layout := range localDueDateLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("due date %q is not a date: use YYYY-MM-DD or an ISO 8601 date-time", s)
}
