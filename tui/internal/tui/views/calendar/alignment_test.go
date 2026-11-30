package calendar

import (
	sharedtypes "crona.work/shared/types"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestAlignmentCalendarZeroAndMissing(t *testing.T) {
	zero := 0
	s := ScoreSelection{
		AnchorDate: "2026-11-30",
		Today:      "2026-11-30",
		Alignment: map[string]sharedtypes.DayAlignmentDay{
			"2026-11-30": {Score: &zero, Status: sharedtypes.DayAlignmentAssessed},
			"2026-11-29": {Status: sharedtypes.DayAlignmentPartial},
		},
	}
	text, _, ok := s.dayValue("2026-11-30", 6, false)
	if !ok || text != "0" {
		t.Fatal("measured zero lost")
	}
	_, _, ok = s.dayValue("2026-11-29", 6, false)
	if ok {
		t.Fatal("missing value scored")
	}
	date, _ := parseISODate("2026-11-29")
	today, _ := parseISODate(s.Today)
	box := ansi.Strip(DayBox(testTheme(), s, date, today, today, today, 7))
	if strings.Contains(box, "…") || !strings.Contains(box, "—") {
		t.Fatalf("unassessed remained loading: %s", box)
	}
}
