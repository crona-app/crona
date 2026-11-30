package model

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/tui/commands"
	"testing"
)

func TestDayAlignmentGenerationRejectsStale(t *testing.T) {
	m := reviewModel()
	m.client = api.NewClient("unix", "unused")
	m.client.InvalidateAlignment()
	score := 88
	s := &api.DayAlignmentSummary{
		StartDate: "2026-10-14",
		EndDate:   "2026-10-14",
		Score:     &score,
		Status:    sharedtypes.DayAlignmentAssessed,
	}
	next, _ := m.Update(
		commands.DayAlignmentLoadedMsg{
			Start:      s.StartDate,
			End:        s.EndDate,
			WindowDays: 1,
			Summary:    s,
			Generation: 0,
		},
	)
	m = next.(Model)
	if m.dailyAlignment != nil {
		t.Fatal("accepted stale generation")
	}
	next, _ = m.Update(
		commands.DayAlignmentLoadedMsg{
			Start:      s.StartDate,
			End:        s.EndDate,
			WindowDays: 1,
			Summary:    s,
			Generation: 1,
		},
	)
	m = next.(Model)
	if m.dailyAlignment == nil || *m.dailyAlignment.Score != 88 {
		t.Fatal("lost current generation")
	}
}
func TestAlignmentInvalidationEvents(t *testing.T) {
	for _, tc := range []struct {
		event string
		want  bool
	}{{"session.started", false}, {"session.stopped", false}, {"timer.tick", false}, {"session.ended", true}, {"session.history_changed", true}, {"settings.changed", true}, {"issue.updated", true}, {"day.start", true}, {"data.reset", true}} {
		if alignmentEventInvalidates(tc.event) != tc.want {
			t.Fatalf("%s", tc.event)
		}
	}
}
