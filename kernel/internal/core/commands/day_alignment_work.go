package commands

import (
	"crona.work/kernel/internal/store/repositories"
	"sort"
	"time"
)

type alignmentDayWork struct {
	Records             []repositories.AlignmentWorkRecord
	Overlap, Incomplete bool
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
		var end time.Time
		for _, r := range out[i].Records {
			if !r.Located {
				continue
			}
			if r.Start.Before(end) {
				out[i].Overlap = true
			}
			if r.End.After(end) {
				end = r.End
			}
		}
	}
	return out, nil
}
