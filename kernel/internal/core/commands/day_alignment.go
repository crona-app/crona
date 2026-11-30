package commands

import (
	"context"
	"crona.work/kernel/internal/core"
	"crona.work/kernel/internal/dayboundary"
	shareddto "crona.work/shared/dto"
	sharedtypes "crona.work/shared/types"
	"fmt"
	"time"
)

// ComputeDayAlignmentRange assesses recorded work against current boundaries and retained plans.
// It is a read-only calculation; it never finalizes or changes plan entries.
func ComputeDayAlignmentRange(
	ctx context.Context,
	c *core.Context,
	input shareddto.DateRangeQuery,
) ([]sharedtypes.DayAlignmentDay, error) {
	if err := validateRange(input.Start, input.End); err != nil {
		return nil, err
	}
	settings, err := c.CoreSettings.Get(ctx, c.UserID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return nil, fmt.Errorf("alignment: settings unavailable")
	}
	loc := time.Local
	if c.Location != nil {
		loc = c.Location()
	}
	if loc == nil {
		loc = time.Local
	}
	now, err := time.Parse(time.RFC3339Nano, c.Now())
	if err != nil {
		return nil, fmt.Errorf("alignment clock: %w", err)
	}
	today := dayboundary.LogicalDate(now.In(loc), settings.StartOfDay)
	settings = settingsWithLiveAwayDate(settings, today)
	windows := []alignmentDayWindow{}
	for date := range eachDate(input.Start, input.End) {
		w, e := alignmentWindows(date, settings, loc)
		if e != nil {
			return nil, e
		}
		windows = append(windows, w)
	}
	records, err := c.Sessions.ListAlignmentWork(
		ctx,
		c.UserID,
		windows[0].ReportStart,
		windows[len(windows)-1].ReportEnd,
	)
	if err != nil {
		return nil, err
	}
	work, err := splitAlignmentWork(records, windows)
	if err != nil {
		return nil, err
	}
	plans, err := c.DailyPlans.ListByDateRange(ctx, c.UserID, input.Start, input.End)
	if err != nil {
		return nil, err
	}
	membership := map[string]map[int64]bool{}
	for _, plan := range plans {
		set := map[int64]bool{}
		for _, entry := range plan.Entries {
			set[entry.IssueID] = true
		}
		membership[plan.Date] = set
	}
	out := make([]sharedtypes.DayAlignmentDay, 0, len(windows))
	for i, w := range windows {
		t := alignmentTotals{
			HasPlan:          len(membership[w.Date]) > 0,
			HasWindow:        w.HasWindow,
			Away:             settings.IsAwayDate(w.Date),
			Future:           w.Date > today,
			Provisional:      w.Date == today,
			Overlap:          work[i].Overlap,
			WorkDataComplete: !work[i].Incomplete && !work[i].Overlap,
		}
		for _, r := range work[i].Records {
			t.Worked += r.WorkSeconds
			if membership[w.Date][r.IssueID] {
				t.Planned += r.WorkSeconds
			}
			if !r.Located {
				t.Unlocated += r.WorkSeconds
				continue
			}
			a, b := r.Start, r.End
			if a.Before(w.WorkStart) {
				a = w.WorkStart
			}
			if b.After(w.WorkEnd) {
				b = w.WorkEnd
			}
			if w.HasWindow && b.After(a) {
				t.Inside += int(b.Sub(a).Seconds())
			}
		}
		d := evaluateAlignmentDay(w.Date, t)
		d.Timezone = loc.String()
		d.ReportStart = w.ReportStart.Format(time.RFC3339Nano)
		d.ReportEnd = w.ReportEnd.Format(time.RFC3339Nano)
		if w.HasWindow {
			d.WindowStart = w.WorkStart.Format(time.RFC3339Nano)
			d.WindowEnd = w.WorkEnd.Format(time.RFC3339Nano)
		}
		out = append(out, d)
	}
	return out, nil
}

// ComputeDayAlignmentSummary averages eligible daily values, rather than pooling time.
func ComputeDayAlignmentSummary(
	ctx context.Context,
	c *core.Context,
	input shareddto.DashboardSummaryQuery,
) (*sharedtypes.DayAlignmentSummary, error) {
	if input.RepoID != nil || input.StreamID != nil || input.IssueID != nil || input.Tags != nil ||
		input.GroupBy != "" {
		return nil, fmt.Errorf(
			"day alignment supports whole-day date ranges only; scope filters are unsupported",
		)
	}
	days, err := ComputeDayAlignmentRange(
		ctx,
		c,
		shareddto.DateRangeQuery{Start: input.Start, End: input.End},
	)
	if err != nil {
		return nil, err
	}
	summary := aggregateAlignmentDays(input.Start, input.End, days)
	return &summary, nil
}
