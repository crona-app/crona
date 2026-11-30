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
	s := &api.DayAlignmentSummary{StartDate: "2026-10-14", EndDate: "2026-10-14", Score: &score, Status: sharedtypes.DayAlignmentAssessed}
	next, _ := m.Update(commands.DayAlignmentLoadedMsg{Start: s.StartDate, End: s.EndDate, WindowDays: 1, Summary: s, Generation: 0})
	m = next.(Model)
	if m.dailyAlignment != nil {
		t.Fatal("accepted stale generation")
	}
	next, _ = m.Update(commands.DayAlignmentLoadedMsg{Start: s.StartDate, End: s.EndDate, WindowDays: 1, Summary: s, Generation: 1})
	m = next.(Model)
	if m.dailyAlignment == nil || *m.dailyAlignment.Score != 88 {
		t.Fatal("lost current generation")
	}
}
