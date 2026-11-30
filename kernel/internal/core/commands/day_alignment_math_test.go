package commands

import (
	sharedtypes "crona.work/shared/types"
	"encoding/json"
	"strings"
	"testing"
)

func TestDayAlignmentFormula(t *testing.T) {
	for _, tc := range []struct{ w, p, i, want int }{{14400, 10800, 14400, 88}, {1800, 1800, 1800, 100}, {14400, 0, 7200, 25}, {100, 0, 0, 0}} {
		d := evaluateAlignmentDay(
			"2026-11-30",
			alignmentTotals{
				Worked:           tc.w,
				Planned:          tc.p,
				Inside:           tc.i,
				HasPlan:          true,
				HasWindow:        true,
				WorkDataComplete: true,
			},
		)
		if d.Score == nil || *d.Score != tc.want {
			t.Fatalf("%+v: %+v", tc, d)
		}
	}
}
func TestDayAlignmentAvailability(t *testing.T) {
	for _, tc := range []struct {
		name         string
		t            alignmentTotals
		status       sharedtypes.DayAlignmentStatus
		plan, rhythm bool
	}{
		{"no work", alignmentTotals{WorkDataComplete: true}, sharedtypes.DayAlignmentNotAssessed, false, false},
		{"no plan", alignmentTotals{Worked: 100, Inside: 100, HasWindow: true, WorkDataComplete: true}, sharedtypes.DayAlignmentPartial, false, true},
		{"no window", alignmentTotals{Worked: 100, Planned: 100, HasPlan: true, WorkDataComplete: true}, sharedtypes.DayAlignmentPartial, true, false},
		{"away", alignmentTotals{Worked: 100, Away: true}, sharedtypes.DayAlignmentAway, false, false},
		{"future", alignmentTotals{Future: true}, sharedtypes.DayAlignmentFuture, false, false},
		{"unlocated", alignmentTotals{Worked: 100, Unlocated: 10, HasPlan: true, HasWindow: true, WorkDataComplete: true}, sharedtypes.DayAlignmentPartial, true, false},
		{"overlap", alignmentTotals{Worked: 100, HasPlan: true, HasWindow: true, Overlap: true}, sharedtypes.DayAlignmentNotAssessed, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := evaluateAlignmentDay("2026-11-30", tc.t)
			if d.Status != tc.status || (d.PlanPercent != nil) != tc.plan ||
				(d.RhythmPercent != nil) != tc.rhythm {
				t.Fatalf("%+v", d)
			}
			b, _ := json.Marshal(d)
			if !strings.Contains(string(b), `"score":null`) {
				t.Fatalf("%s", b)
			}
		})
	}
}
func TestDayAlignmentMean(t *testing.T) {
	days := []sharedtypes.DayAlignmentDay{
		evaluateAlignmentDay(
			"a",
			alignmentTotals{Worked: 100, HasPlan: true, HasWindow: true, WorkDataComplete: true},
		),
		evaluateAlignmentDay(
			"b",
			alignmentTotals{
				Worked:           10000,
				Planned:          10000,
				Inside:           10000,
				HasPlan:          true,
				HasWindow:        true,
				WorkDataComplete: true,
			},
		),
		evaluateAlignmentDay(
			"c",
			alignmentTotals{Away: true},
		), evaluateAlignmentDay("d", alignmentTotals{WorkDataComplete: true})}
	s := aggregateAlignmentDays("a", "d", days)
	if s.Score == nil || *s.Score != 50 || s.AssessedDays != 2 || s.AwayDays != 1 {
		t.Fatalf("%+v", s)
	}
	days = nil
	for _, n := range []int{1, 3} {
		days = append(
			days,
			evaluateAlignmentDay(
				"a",
				alignmentTotals{
					Worked:           100,
					Planned:          n,
					HasPlan:          true,
					HasWindow:        true,
					WorkDataComplete: true,
				},
			),
		)
	}
	s = aggregateAlignmentDays("a", "b", days)
	if s.Score == nil || *s.Score != 1 {
		t.Fatalf("double rounded: %+v", s)
	}
}
