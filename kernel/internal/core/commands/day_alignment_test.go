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

func TestComputeDayAlignmentCountsOverlappingSessionsOnce(t *testing.T) {
	ctx := context.Background()
	c, _, issue := newTimerTestContext(t, func() string { return "2026-11-30T20:00:00Z" })
	c.Location = func() *time.Location { return time.UTC }
	for key, value := range map[sharedtypes.CoreSettingsKey]any{
		sharedtypes.CoreSettingsKeyStartOfDay: sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "09:00"},
		sharedtypes.CoreSettingsKeyEndOfDay:   sharedtypes.DayBoundarySchedule{Enabled: true, DefaultTime: "12:00"},
	} {
		if err := c.CoreSettings.SetSetting(ctx, c.UserID, key, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := commitIssueToDailyPlan(ctx, c, issue.ID, "2026-11-30", c.Now()); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"2026-11-30T09:00:00Z", "2026-11-30T12:00:00Z"},
		{"2026-11-30T10:00:00Z", "2026-11-30T13:00:00Z"},
	} {
		seconds := 3 * 3600
		end := pair[1]
		_, err := c.Sessions.CreateCompleted(ctx, sharedtypes.Session{
			ID: uuid.NewString(), IssueID: issue.ID, StartTime: pair[0], EndTime: &end,
			DurationSeconds: &seconds,
		}, c.UserID, c.DeviceID, c.Now())
		if err != nil {
			t.Fatal(err)
		}
	}
	days, err := ComputeDayAlignmentRange(ctx, c, shareddto.DateRangeQuery{
		Start: "2026-11-30", End: "2026-11-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	day := days[0]
	if day.WorkedSeconds != 4*3600 || day.PlannedWorkedSeconds != 4*3600 ||
		day.InsideWindowSeconds != 3*3600 || day.Score == nil || *day.Score != 88 ||
		day.Status != sharedtypes.DayAlignmentAssessed {
		t.Fatalf("overlapping sessions should count once: %+v", day)
	}
	if len(day.Reasons) != 1 || day.Reasons[0] != sharedtypes.AlignmentOverlapCountedOnce {
		t.Fatalf("expected an overlap explanation: %+v", day.Reasons)
	}
}
