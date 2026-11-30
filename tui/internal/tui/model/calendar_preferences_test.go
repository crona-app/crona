package model

import (
	"strings"
	"testing"

	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/tui/commands"
)

func TestCalendarMetricsCacheFeedsDialog(t *testing.T) {
	m := reviewModel()
	m.date = "2026-10-14"
	m.dialog = "summary_calendar"
	m.dialogDateMonth = "2026-10-01"
	m.dialogDateCursor = "2026-10-14"
	m.settings = &api.CoreSettings{
		CalendarHeatmap: true,
		CalendarMetric:  sharedtypes.CalendarMetricWorkingTime,
	}
	m.summarySnapshot = &api.SummarySnapshot{
		Date:         m.date,
		CalendarWork: map[string]int{"2026-09-30": 3600},
	}
	next, _ := m.Update(
		commands.SummaryCalendarScoresLoadedMsg{
			Start:   "2026-10-01",
			End:     "2026-10-31",
			Metrics: []api.DailyMetricsDay{{Date: m.date, WorkedSeconds: 9000}},
		},
	)
	m = next.(Model)
	if m.summarySnapshot.CalendarWork["2026-09-30"] != 3600 {
		t.Fatal("lost previously loaded month")
	}
	state := m.dialogRenderState()
	if !state.CalendarHeatmap || state.CalendarMetric != sharedtypes.CalendarMetricWorkingTime ||
		!strings.Contains(state.DateGrid, "2h30m") {
		t.Fatalf("calendar preferences or metrics not rendered: %+v", state)
	}
}
