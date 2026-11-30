package commands

import (
	"context"
	shareddto "crona.work/shared/dto"
	sharedtypes "crona.work/shared/types"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestDayAlignmentRecordsAndHistory(t *testing.T) {
	ctx := context.Background()
	c, _, issue := newTimerTestContext(t, func() string { return "2026-11-30T20:00:00Z" })
	c.Location = func() *time.Location { return time.UTC }
	c.CurrentDate = func() string { return "2026-11-30" }
	for key, v := range map[sharedtypes.CoreSettingsKey]any{sharedtypes.CoreSettingsKeyStartOfDay: sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "09:00"}, sharedtypes.CoreSettingsKeyEndOfDay: sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "18:00"}} {
		if e := c.CoreSettings.SetSetting(ctx, c.UserID, key, v); e != nil {
			t.Fatal(e)
		}
	}
	start, end := "2026-11-30T10:00:00Z", "2026-11-30T12:00:00Z"
	duration := 7200
	_, e := c.Sessions.CreateCompleted(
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
	input := shareddto.DateRangeQuery{Start: "2026-11-30", End: "2026-12-01"}
	days, e := ComputeDayAlignmentRange(ctx, c, input)
	if e != nil {
		t.Fatal(e)
	}
	if days[0].Score != nil || days[0].RhythmPercent == nil || *days[0].RhythmPercent != 100 ||
		days[1].Status != sharedtypes.DayAlignmentFuture {
		t.Fatalf("%+v", days)
	}
	if e := commitIssueToDailyPlan(ctx, c, issue.ID, "2026-11-30", c.Now()); e != nil {
		t.Fatal(e)
	}
	days, e = ComputeDayAlignmentRange(ctx, c, input)
	if e != nil || days[0].Score == nil || *days[0].Score != 100 {
		t.Fatalf("%+v %v", days, e)
	}
	if e := c.CoreSettings.SetSetting(ctx, c.UserID, sharedtypes.CoreSettingsKeyEndOfDay, sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "11:00"}); e != nil {
		t.Fatal(e)
	}
	days, e = ComputeDayAlignmentRange(ctx, c, input)
	if e != nil || *days[0].Score != 75 || days[0].BoundaryBasis != "current_settings" {
		t.Fatalf("%+v %v", days, e)
	}
	if e := c.CoreSettings.SetSetting(ctx, c.UserID, sharedtypes.CoreSettingsKeyAwayDates, []string{"2026-11-30"}); e != nil {
		t.Fatal(e)
	}
	summary, e := ComputeDayAlignmentSummary(
		ctx,
		c,
		shareddto.DashboardSummaryQuery{Start: "2026-11-30", End: "2026-12-01"},
	)
	if e != nil || summary.Score != nil || summary.AwayDays != 1 {
		t.Fatalf("%+v %v", summary, e)
	}
}
