package agent

import (
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// noon is a Wednesday, in UTC.
var noon = time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)

func at(hour, minute int) time.Time { return time.Date(2026, 3, 4, hour, minute, 0, 0, time.UTC) }

func ptr[T any](v T) *T { return &v }

func TestNextReadsIntervalsShortcutsAndCron(t *testing.T) {
	for schedule, want := range map[string]time.Time{
		"30m":         noon.Add(30 * time.Minute),
		"2h":          noon.Add(2 * time.Hour),
		"1d":          noon.Add(24 * time.Hour),
		"@hourly":     at(13, 0),
		"@every 45m":  noon.Add(45 * time.Minute),
		"0 9 * * 1-5": time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC),
	} {
		got, err := Next(schedule, noon)
		if err != nil || !got.Equal(want) {
			t.Errorf("Next(%q) = %v, %v; want %v", schedule, got, err, want)
		}
	}
}

func TestNextRefusesWhatIsNotASchedule(t *testing.T) {
	for _, schedule := range []string{"", "30s", "soon", "61 * * * *", "0m"} {
		if _, err := Next(schedule, noon); err == nil {
			t.Errorf("Next(%q) gave no error", schedule)
		}
	}
}

func TestNextRunKeepsToTheDatesAndHoursGiven(t *testing.T) {
	utc := Timing{Zone: "UTC"}
	t.Run("starts no sooner than the start date", func(t *testing.T) {
		start := noon.Add(48 * time.Hour)
		got, err := NextRun("1h", noon, Timing{Start: &start, Zone: "UTC"})
		if err != nil || !got.Equal(start.Add(time.Hour)) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("has no run after the end date", func(t *testing.T) {
		end := noon.Add(30 * time.Minute)
		if _, err := NextRun("1h", noon, Timing{End: &end, Zone: "UTC"}); err == nil {
			t.Fatal("a run after the end date was given")
		}
	})
	t.Run("waits for the window to open", func(t *testing.T) {
		timing := utc
		timing.WindowStart, timing.WindowEnd = "14:00", "17:00"
		if got, _ := NextRun("30m", noon, timing); !got.Equal(at(14, 0)) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("goes to tomorrow once the window has shut", func(t *testing.T) {
		timing := utc
		timing.WindowStart, timing.WindowEnd = "09:00", "12:15"
		if got, _ := NextRun("30m", noon, timing); !got.Equal(at(9, 0).AddDate(0, 0, 1)) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("runs a one-shot agent once", func(t *testing.T) {
		if _, err := NextRun("1h", noon, Timing{OneShot: true}); err != nil {
			t.Fatalf("no first run: %v", err)
		}
		if _, err := NextRun("1h", noon, Timing{OneShot: true, LastRunAt: &noon}); err == nil {
			t.Fatal("a second run was given")
		}
	})
}

func TestNextRunReadsCronInTheAgentsZone(t *testing.T) {
	// 09:00 in Brisbane (UTC+10, no daylight saving) is 23:00 UTC the day before.
	got, err := NextRun("0 9 * * *", noon, Timing{Zone: "Australia/Brisbane"})
	if err != nil || !got.Equal(at(23, 0)) {
		t.Fatalf("got %v, %v", got.UTC(), err)
	}
}

func TestInWindow(t *testing.T) {
	timing := Timing{WindowStart: "09:00", WindowEnd: "17:00", Zone: "UTC"}
	for moment, want := range map[time.Time]bool{at(8, 59): false, at(9, 0): true, at(17, 0): true, at(17, 1): false} {
		if got := timing.InWindow(moment); got != want {
			t.Errorf("InWindow(%v) = %v", moment, got)
		}
	}
	if !(Timing{}).InWindow(noon) {
		t.Error("an agent with no window is always in it")
	}
}

func TestPreviewListsTheRunsToCome(t *testing.T) {
	end := noon.Add(150 * time.Minute)
	runs, err := Preview("1h", noon, Timing{End: &end, OneShot: true, LastRunAt: &noon}, 5)
	if err != nil || len(runs) != 2 || !runs[0].Equal(at(13, 0)) || !runs[1].Add(-time.Second).Equal(at(14, 0)) {
		t.Fatalf("got %v, %v", runs, err)
	}
	if _, err := Preview("whenever", noon, Timing{}, 5); err == nil {
		t.Fatal("a schedule that isn't one was previewed")
	}
}

func TestCheck(t *testing.T) {
	due := core.AgentConfig{Enabled: true, Status: core.AgentStatusIdle, NextRunAt: ptr(noon.Add(-time.Minute))}
	with := func(change func(*core.AgentConfig)) core.AgentConfig {
		cfg := due
		change(&cfg)
		return cfg
	}
	for name, test := range map[string]struct {
		cfg  core.AgentConfig
		live bool
		want Verdict
	}{
		"due":                    {due, false, Run},
		"switched off":           {with(func(c *core.AgentConfig) { c.Enabled = false }), false, Wait},
		"not yet":                {with(func(c *core.AgentConfig) { c.NextRunAt = ptr(noon.Add(time.Minute)) }), false, Wait},
		"nothing scheduled":      {with(func(c *core.AgentConfig) { c.NextRunAt = nil }), false, Wait},
		"a run is under way":     {due, true, Wait},
		"ran too recently":       {with(func(c *core.AgentConfig) { c.LastRunAt = ptr(noon.Add(-4 * time.Minute)) }), false, Wait},
		"its own least interval": {with(func(c *core.AgentConfig) { c.LastRunAt, c.MinIntervalMins = ptr(noon.Add(-4*time.Minute)), 1 }), false, Run},
		"before its start date":  {with(func(c *core.AgentConfig) { c.StartDate = ptr(noon.Add(time.Hour)) }), false, Wait},
		"past its end date":      {with(func(c *core.AgentConfig) { c.EndDate = ptr(noon.Add(-time.Hour)) }), false, Expire},
		"outside its hours": {with(func(c *core.AgentConfig) {
			c.ActiveWindowStart, c.ActiveWindowEnd, c.Timezone = "13:00", "14:00", "UTC"
		}), false, Wait},
		"marked running, and is": {with(func(c *core.AgentConfig) {
			c.Status, c.RunStartedAt = core.AgentStatusRunning, ptr(noon.Add(-time.Hour))
		}), true, Wait},
		"marked running lately": {with(func(c *core.AgentConfig) {
			c.Status, c.RunStartedAt = core.AgentStatusRunning, ptr(noon.Add(-time.Minute))
		}), false, Wait},
		"left running by a crash": {with(func(c *core.AgentConfig) {
			c.Status, c.RunStartedAt = core.AgentStatusRunning, ptr(noon.Add(-11*time.Minute))
		}), false, Unstick},
	} {
		if got := Check(test.cfg, noon, test.live); got != test.want {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}
