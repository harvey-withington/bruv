// Package agent is the rules of a card's agent: when it runs, what a
// finished run does to its settings, what stops a run that is going
// nowhere, and what it is told. Nothing here reads a file, calls a model
// or keeps time: the app's agent host (internal/app) does those and asks
// this package what to do, so every rule can be tested with a clock in
// hand.
package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ScheduleSyntax says what a schedule may be, for a model setting one.
const ScheduleSyntax = "Interval ('30m', '2h', '1d'; minimum 1m), cron shortcut ('@hourly', '@daily', '@weekly', '@every 45m') " +
	"or 5-field cron ('0 9 * * 1-5' = weekdays 09:00, in `timezone`). Empty = runs only when triggered."

var intervalRe = regexp.MustCompile(`^(\d+)([smhd])$`)

var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

// Next is the first time after from that a schedule asks for a run. A
// schedule is an interval ("30m", "2h", "1d"), a cron shortcut ("@daily",
// "@every 45m") or a five-field cron expression, which is read in from's
// time zone.
func Next(schedule string, from time.Time) (time.Time, error) {
	if schedule == "" {
		return time.Time{}, fmt.Errorf("empty schedule")
	}
	if m := intervalRe.FindStringSubmatch(schedule); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid interval %q", schedule)
		}
		unit := map[string]time.Duration{"s": time.Second, "m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[m[2]]
		every := time.Duration(n) * unit
		if every < time.Minute {
			return time.Time{}, fmt.Errorf("interval %q too short (minimum 1m)", schedule)
		}
		return from.Add(every), nil
	}
	parsed, err := cronParser.Parse(schedule)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid schedule %q: %w", schedule, err)
	}
	return parsed.Next(from), nil
}

// Timing is what holds a schedule back: the dates it runs between, the
// hours of the day it keeps to, and whether it runs only once.
type Timing struct {
	Start, End             *time.Time
	WindowStart, WindowEnd string // "HH:MM"; both or neither
	OneShot                bool
	LastRunAt              *time.Time
	// Zone is the IANA zone a cron schedule and the window are read in;
	// empty, or one this machine doesn't know, is local time.
	Zone string
}

// TimingOf is an agent's timing as its settings give it.
func TimingOf(cfg core.AgentConfig) Timing {
	return Timing{
		Start: cfg.StartDate, End: cfg.EndDate,
		WindowStart: cfg.ActiveWindowStart, WindowEnd: cfg.ActiveWindowEnd,
		OneShot: cfg.OneShot, LastRunAt: cfg.LastRunAt, Zone: cfg.Timezone,
	}
}

// location is the zone the timing is read in.
func (t Timing) location() *time.Location {
	if t.Zone != "" {
		if loc, err := time.LoadLocation(t.Zone); err == nil {
			return loc
		}
	}
	return time.Local
}

// NextRun is the first time after from that the schedule asks for a run
// the timing allows. An error means there is none: the one run of a
// one-shot agent has happened, or the next would fall after the end date.
func NextRun(schedule string, from time.Time, timing Timing) (time.Time, error) {
	if timing.OneShot && timing.LastRunAt != nil {
		return time.Time{}, fmt.Errorf("the agent runs once, and has")
	}
	loc := timing.location()
	if timing.Start != nil && from.Before(*timing.Start) {
		from = *timing.Start
	}
	next, err := Next(schedule, from.In(loc))
	if err != nil {
		return time.Time{}, err
	}
	if start, end, ok := timing.window(next.In(loc)); ok {
		switch at := next.In(loc); {
		case at.Before(start):
			next = start
		case at.After(end):
			next = start.AddDate(0, 0, 1)
		}
	}
	if timing.End != nil && next.After(*timing.End) {
		return time.Time{}, fmt.Errorf("the next run would be after the end date")
	}
	return next, nil
}

// window is the day's active hours on the day of at; ok is false when the
// timing has none.
func (t Timing) window(at time.Time) (start, end time.Time, ok bool) {
	if t.WindowStart == "" || t.WindowEnd == "" {
		return time.Time{}, time.Time{}, false
	}
	clock := func(hm string) time.Time {
		hour, minute := parseHM(hm)
		return time.Date(at.Year(), at.Month(), at.Day(), hour, minute, 0, 0, at.Location())
	}
	return clock(t.WindowStart), clock(t.WindowEnd), true
}

// InWindow reports whether now is within the day's active hours; always
// when the timing has none.
func (t Timing) InWindow(now time.Time) bool {
	start, end, ok := t.window(now.In(t.location()))
	return !ok || (!now.Before(start) && !now.After(end))
}

// parseHM reads "HH:MM"; what isn't one reads as midnight.
func parseHM(hm string) (hour, minute int) {
	_, _ = fmt.Sscanf(hm, "%d:%d", &hour, &minute)
	return hour, minute
}

// Preview is the next count runs of a schedule from now, fewer when the
// timing ends them sooner.
func Preview(schedule string, from time.Time, timing Timing, count int) ([]time.Time, error) {
	if _, err := Next(schedule, from); err != nil {
		return nil, err
	}
	timing.OneShot, timing.LastRunAt = false, nil
	runs := make([]time.Time, 0, count)
	for len(runs) < count {
		next, err := NextRun(schedule, from, timing)
		if err != nil {
			break
		}
		runs = append(runs, next)
		from = next.Add(time.Second)
	}
	return runs, nil
}
