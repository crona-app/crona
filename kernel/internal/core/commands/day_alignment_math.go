package commands

import (
	sharedtypes "crona.work/shared/types"
	"math"
)

type alignmentTotals struct {
	Worked, Planned, Inside, Unlocated                                       int
	HasPlan, HasWindow, Away, Future, Provisional, Overlap, WorkDataComplete bool
}

func alignmentPercent(part, total int) *float64 {
	v := 100 * float64(max(0, min(part, total))) / float64(total)
	return &v
}
func evaluateAlignmentDay(date string, t alignmentTotals) sharedtypes.DayAlignmentDay {
	d := sharedtypes.DayAlignmentDay{
		Date:                 date,
		Status:               sharedtypes.DayAlignmentNotAssessed,
		Reasons:              []sharedtypes.DayAlignmentReason{},
		WorkedSeconds:        t.Worked,
		PlannedWorkedSeconds: t.Planned,
		InsideWindowSeconds:  t.Inside,
		UnlocatedWorkSeconds: t.Unlocated,
		WorkDataComplete:     t.WorkDataComplete,
		Provisional:          t.Provisional,
		BoundaryBasis:        "current_settings",
	}
	switch {
	case t.Away:
		d.Status = sharedtypes.DayAlignmentAway
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentAway)
		return d
	case t.Future:
		d.Status = sharedtypes.DayAlignmentFuture
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentFuture)
		return d
	case t.WorkDataComplete && t.Worked == 0:
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentNoWork)
		return d
	}
	if !t.HasPlan {
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentNoPlan)
	}
	if !t.HasWindow {
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentMissingBoundaries)
	}
	if t.Unlocated > 0 || !t.WorkDataComplete && !t.Overlap {
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentUnlocatedWork)
	}
	if t.Overlap {
		d.Reasons = append(d.Reasons, sharedtypes.AlignmentOverlappingWork)
	}
	if t.WorkDataComplete && !t.Overlap && t.Worked > 0 {
		if t.HasPlan {
			d.PlanPercent = alignmentPercent(t.Planned, t.Worked)
		}
		if t.HasWindow && t.Unlocated == 0 {
			d.RhythmPercent = alignmentPercent(t.Inside, t.Worked)
		}
	}
	if d.PlanPercent != nil && d.RhythmPercent != nil {
		v := int(math.Round((*d.PlanPercent + *d.RhythmPercent) / 2))
		d.Score = &v
		d.Status = sharedtypes.DayAlignmentAssessed
	} else if d.PlanPercent != nil || d.RhythmPercent != nil {
		d.Status = sharedtypes.DayAlignmentPartial
	}
	return d
}

func aggregateAlignmentDays(
	start, end string,
	days []sharedtypes.DayAlignmentDay,
) sharedtypes.DayAlignmentSummary {
	s := sharedtypes.DayAlignmentSummary{
		StartDate:        start,
		EndDate:          end,
		AlgorithmVersion: "day_alignment_v1",
		Status:           sharedtypes.DayAlignmentNotAssessed,
		BoundaryBasis:    "current_settings",
	}
	var combined, plan, rhythm float64
	seenReasons := map[sharedtypes.DayAlignmentReason]bool{}
	for _, d := range days {
		for _, reason := range d.Reasons {
			if !seenReasons[reason] {
				seenReasons[reason] = true
				s.Reasons = append(s.Reasons, reason)
			}
		}
		s.Provisional = s.Provisional || d.Provisional
		switch d.Status {
		case sharedtypes.DayAlignmentAway:
			s.AwayDays++
			continue
		case sharedtypes.DayAlignmentFuture:
			s.FutureDays++
			continue
		}
		if d.Score != nil && d.PlanPercent != nil && d.RhythmPercent != nil {
			s.AssessedDays++
			combined += (*d.PlanPercent + *d.RhythmPercent) / 2
		} else {
			s.UnassessedDays++
		}
		if d.PlanPercent != nil {
			s.PlanAssessedDays++
			plan += *d.PlanPercent
		}
		if d.RhythmPercent != nil {
			s.RhythmAssessedDays++
			rhythm += *d.RhythmPercent
		}
	}
	if s.PlanAssessedDays > 0 {
		v := plan / float64(s.PlanAssessedDays)
		s.PlanPercent = &v
	}
	if s.RhythmAssessedDays > 0 {
		v := rhythm / float64(s.RhythmAssessedDays)
		s.RhythmPercent = &v
	}
	switch {
	case s.AssessedDays > 0:
		v := int(math.Round(combined / float64(s.AssessedDays)))
		s.Score = &v
		s.Status = sharedtypes.DayAlignmentAssessed
	case s.PlanPercent != nil || s.RhythmPercent != nil:
		s.Status = sharedtypes.DayAlignmentPartial
	case s.AwayDays > 0 && s.AwayDays+s.FutureDays == len(days):
		s.Status = sharedtypes.DayAlignmentAway
	case s.FutureDays > 0 && s.FutureDays == len(days):
		s.Status = sharedtypes.DayAlignmentFuture
	}
	return s
}
