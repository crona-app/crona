package commands

import (
	"crona.work/kernel/internal/store/repositories"
	"sort"
	"time"
)

type alignmentDayWork struct {
	Records    []repositories.AlignmentWorkRecord
	Incomplete bool
}

func splitAlignmentWork(
	records []repositories.AlignmentWorkRecord,
	windows []alignmentDayWindow,
) ([]alignmentDayWork, error) {
	out := make([]alignmentDayWork, len(windows))
	for _, r := range records {
		candidates := []int{}
		for i, w := range windows {
			if r.Start.Before(w.ReportEnd) && r.End.After(w.ReportStart) {
				candidates = append(candidates, i)
			}
		}
		if !r.Located {
			for _, i := range candidates {
				w := windows[i]
				if r.Start.Before(w.ReportStart) || r.End.After(w.ReportEnd) {
					out[i].Incomplete = true
				} else {
					out[i].Records = append(out[i].Records, r)
				}
			}
			continue
		}
		for _, i := range candidates {
			w := windows[i]
			v := r
			if v.Start.Before(w.ReportStart) {
				v.Start = w.ReportStart
			}
			if v.End.After(w.ReportEnd) {
				v.End = w.ReportEnd
			}
			v.WorkSeconds = int(v.End.Sub(v.Start).Seconds())
			if v.WorkSeconds > 0 {
				out[i].Records = append(out[i].Records, v)
			}
		}
	}
	for i := range out {
		sort.SliceStable(
			out[i].Records,
			func(a, b int) bool { return out[i].Records[a].Start.Before(out[i].Records[b].Start) },
		)
	}
	return out, nil
}

type alignmentIntervalMeasures struct {
	Worked, Planned, Inside int
	Overlap                 bool
}

// measureAlignmentIntervals unions located work so concurrent recordings never double-count time.
func measureAlignmentIntervals(
	records []repositories.AlignmentWorkRecord,
	plannedIssues map[int64]bool,
	window alignmentDayWindow,
) alignmentIntervalMeasures {
	points := make([]time.Time, 0, len(records)*2+2)
	for _, r := range records {
		if r.Located && r.End.After(r.Start) {
			points = append(points, r.Start, r.End)
		}
	}
	if window.HasWindow {
		points = append(points, window.WorkStart, window.WorkEnd)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Before(points[j]) })
	unique := points[:0]
	for _, point := range points {
		if len(unique) == 0 || !point.Equal(unique[len(unique)-1]) {
			unique = append(unique, point)
		}
	}
	var worked, planned, inside time.Duration
	totalsOverlap := false
	for i := 0; i+1 < len(unique); i++ {
		start, end := unique[i], unique[i+1]
		if !end.After(start) {
			continue
		}
		active, onPlan, overlap := false, false, false
		for _, r := range records {
			if r.Located && r.Start.Before(end) && r.End.After(start) {
				if active {
					overlap = true
				}
				active = true
				onPlan = onPlan || plannedIssues[r.IssueID]
			}
		}
		if !active {
			continue
		}
		if overlap {
			totalsOverlap = true
		}
		worked += end.Sub(start)
		if onPlan {
			planned += end.Sub(start)
		}
		if window.HasWindow {
			a, b := start, end
			if a.Before(window.WorkStart) {
				a = window.WorkStart
			}
			if b.After(window.WorkEnd) {
				b = window.WorkEnd
			}
			if b.After(a) {
				inside += b.Sub(a)
			}
		}
	}
	return alignmentIntervalMeasures{
		Worked:  int(worked.Seconds()),
		Planned: int(planned.Seconds()),
		Inside:  int(inside.Seconds()),
		Overlap: totalsOverlap,
	}
}
