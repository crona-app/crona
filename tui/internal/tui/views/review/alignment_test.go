package review

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	types "crona.work/tui/internal/tui/views/types"
	"math"
	"testing"
)

func TestAlignmentSeriesKeepsMissingGapsAndZero(t *testing.T) {
	zero := 0
	s := types.ContentState{
		DashboardDate:    "2026-11-30",
		ReviewWindowEnd:  "2026-11-30",
		ReviewWindowDays: 7,
		ReviewAlignment: []api.DayAlignmentDay{
			{Date: "2026-11-30", Status: sharedtypes.DayAlignmentAssessed, Score: &zero},
			{Date: "2026-11-29", Status: sharedtypes.DayAlignmentPartial},
			{Date: "2026-11-28", Status: sharedtypes.DayAlignmentAway},
		},
	}
	series := collectSeries(s)
	if len(series.focus) != 7 || series.focus[6] != 0 || !math.IsNaN(series.focus[5]) ||
		!math.IsNaN(series.focus[4]) {
		t.Fatalf("%v", series.focus)
	}
}
