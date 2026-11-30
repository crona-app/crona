package commands

import (
	sharedtypes "crona.work/shared/types"
	"testing"
	"time"
)

func TestAlignmentWindow(t *testing.T) {
	settings := &sharedtypes.CoreSettings{
		StartOfDay: sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "09:00"},
		EndOfDay:   sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "18:00"},
	}
	w, err := alignmentWindows("2026-11-30", settings, time.UTC)
	if err != nil || !w.HasWindow || w.WorkEnd.Sub(w.WorkStart) != 9*time.Hour ||
		w.ReportEnd.Sub(w.ReportStart) != 24*time.Hour {
		t.Fatalf("%+v %v", w, err)
	}
	settings.StartOfDay.DefaultTime = "22:00"
	settings.EndOfDay.DefaultTime = "06:00"
	settings.EndOfDay.WeekdayOverrides = map[int]string{2: "07:00"}
	w, err = alignmentWindows("2026-11-30", settings, time.UTC)
	if err != nil || w.WorkEnd.Format(time.RFC3339) != "2026-12-01T07:00:00Z" {
		t.Fatalf("%+v %v", w, err)
	}
	settings.EndOfDay.Enabled = false
	w, _ = alignmentWindows("2026-11-30", settings, time.UTC)
	if w.HasWindow {
		t.Fatal("disabled end")
	}
	settings.EndOfDay.Enabled = true
	settings.EndOfDay.DefaultTime = "22:00"
	w, _ = alignmentWindows("2026-11-30", settings, time.UTC)
	if w.HasWindow {
		t.Fatal("equal end")
	}
	settings.StartOfDay.Enabled = false
	w, _ = alignmentWindows("2026-11-30", settings, time.UTC)
	if w.HasWindow || w.ReportStart.Hour() != 0 {
		t.Fatal("disabled start")
	}
}
func TestAlignmentWindowDST(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	s := &sharedtypes.CoreSettings{
		StartOfDay: sharedtypes.DefaultStartOfDaySchedule(),
		EndOfDay:   sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "08:00"},
	}
	for _, tc := range []struct {
		date  string
		hours int
	}{{"2026-03-08", 7}, {"2026-11-01", 9}} {
		w, e := alignmentWindows(tc.date, s, loc)
		if e != nil || w.WorkEnd.Sub(w.WorkStart) != time.Duration(tc.hours)*time.Hour {
			t.Fatalf("%+v %v", w, e)
		}
	}
}
