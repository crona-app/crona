package commands

import (
	"context"
	"crona.work/kernel/internal/store/repositories"
	sharedtypes "crona.work/shared/types"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestAlignmentWorkOverlapAndBreaks(t *testing.T) {
	ctx := context.Background()
	c, _, issue := newTimerTestContext(t, func() string { return "2026-11-30T20:00:00Z" })
	start, end := "2026-11-30T08:00:00Z", "2026-11-30T20:00:00Z"
	duration := 12 * 3600
	s, e := c.Sessions.CreateCompleted(
		ctx,
		sharedtypes.Session{
			ID:              uuid.NewString(),
			IssueID:         issue.ID,
			StartTime:       start,
			EndTime:         &end,
			DurationSeconds: &duration,
		},
		c.UserID,
		c.DeviceID,
		c.Now(),
	)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct {
		start, end string
		kind       sharedtypes.SessionSegmentType
	}{{start, "2026-11-30T10:00:00Z", sharedtypes.SessionSegmentWork}, {"2026-11-30T10:00:00Z", "2026-11-30T11:00:00Z", sharedtypes.SessionSegmentRest}, {"2026-11-30T11:00:00Z", end, sharedtypes.SessionSegmentWork}} {
		_, e = c.SessionSegments.CreateEnded(
			ctx,
			sharedtypes.SessionSegment{
				ID:          uuid.NewString(),
				SessionID:   s.ID,
				UserID:      c.UserID,
				DeviceID:    c.DeviceID,
				SegmentType: v.kind,
				StartTime:   v.start,
				EndTime:     &v.end,
				CreatedAt:   c.Now(),
			},
		)
		if e != nil {
			t.Fatal(e)
		}
	}
	since, _ := time.Parse(time.RFC3339, "2026-11-30T09:00:00Z")
	until := since.Add(9 * time.Hour)
	rows, e := c.Sessions.ListAlignmentWork(ctx, c.UserID, since, until)
	if e != nil || len(rows) != 2 {
		t.Fatalf("rows %+v %v", rows, e)
	}
	window := alignmentDayWindow{
		Date:        "2026-11-30",
		ReportStart: since,
		ReportEnd:   since.Add(24 * time.Hour),
		WorkStart:   since,
		WorkEnd:     until,
		HasWindow:   true,
	}
	split, e := splitAlignmentWork(rows, []alignmentDayWindow{window})
	if e != nil || len(split) != 1 {
		t.Fatalf("%+v %v", split, e)
	}
	total := 0
	for _, r := range split[0].Records {
		total += r.WorkSeconds
	}
	if total != 10*3600 {
		t.Fatalf("work clipped incorrectly: %d", total)
	}
	other, e := c.Sessions.ListAlignmentWork(ctx, "another-user", since, until)
	if e != nil || len(other) != 0 {
		t.Fatalf("foreign work: %+v %v", other, e)
	}
}
func TestSplitAlignmentUnknownAndOverlap(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	windows := []alignmentDayWindow{
		{Date: "a", ReportStart: base, ReportEnd: base.Add(24 * time.Hour)},
		{Date: "b", ReportStart: base.Add(24 * time.Hour), ReportEnd: base.Add(48 * time.Hour)},
	}
	rows := []repositories.AlignmentWorkRecord{
		{
			SessionID:   "unknown",
			Start:       base.Add(23 * time.Hour),
			End:         base.Add(25 * time.Hour),
			WorkSeconds: 3600,
			Located:     false,
		},
	}
	days, _ := splitAlignmentWork(rows, windows)
	if !days[0].Incomplete || !days[1].Incomplete || len(days[0].Records) != 0 ||
		len(days[1].Records) != 0 {
		t.Fatalf("guessed unknown attribution: %+v", days)
	}
	rows = []repositories.AlignmentWorkRecord{
		{
			SessionID:   "one",
			Start:       base,
			End:         base.Add(2 * time.Hour),
			WorkSeconds: 7200,
			Located:     true,
		},
		{
			SessionID:   "two",
			Start:       base.Add(time.Hour),
			End:         base.Add(3 * time.Hour),
			WorkSeconds: 7200,
			Located:     true,
		},
	}
	days, _ = splitAlignmentWork(rows, windows)
	if days[0].Incomplete || days[1].Incomplete || len(days[0].Records) != 2 {
		t.Fatalf("overlap should remain assessable: %+v", days)
	}
	union := measureAlignmentIntervals(days[0].Records, nil, windows[0])
	if union.Worked != 3*3600 {
		t.Fatalf("overlap should count once, got %d seconds", union.Worked)
	}
}

func TestAlignmentIntervalTotalsCountOverlapOnce(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	window := alignmentDayWindow{
		WorkStart: base,
		WorkEnd:   base.Add(3 * time.Hour),
		HasWindow: true,
	}
	records := []repositories.AlignmentWorkRecord{
		{IssueID: 1, Start: base, End: base.Add(3 * time.Hour), WorkSeconds: 3 * 3600, Located: true},
		{IssueID: 2, Start: base.Add(time.Hour), End: base.Add(4 * time.Hour), WorkSeconds: 3 * 3600, Located: true},
	}
	totals := measureAlignmentIntervals(records, map[int64]bool{1: true}, window)
	if totals.Worked != 4*3600 || totals.Planned != 3*3600 || totals.Inside != 3*3600 {
		t.Fatalf("overlap should count once; got %+v", totals)
	}
	d := evaluateAlignmentDay("2026-11-30", alignmentTotals{
		Worked:           totals.Worked,
		Planned:          totals.Planned,
		Inside:           totals.Inside,
		HasPlan:          true,
		HasWindow:        true,
		Overlap:          totals.Overlap,
		WorkDataComplete: true,
	})
	if d.Score == nil || *d.Score != 75 || d.Status != sharedtypes.DayAlignmentAssessed ||
		len(d.Reasons) != 1 || d.Reasons[0] != sharedtypes.AlignmentOverlapCountedOnce {
		t.Fatalf("overlap should remain assessed with an explanation: %+v", d)
	}
}
