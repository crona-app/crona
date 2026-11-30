package commands

import (
	"context"
	"testing"

	sharedtypes "crona.work/shared/types"
)

func TestCalendarSettingsPersist(t *testing.T) {
	ctx := context.Background()
	coreCtx, _, _ := newTimerTestContext(t, func() string { return "2026-05-24T10:00:00Z" })
	settings, err := coreCtx.CoreSettings.Get(ctx, coreCtx.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if settings.CalendarHeatmap || settings.CalendarMetric != sharedtypes.CalendarMetricFocusScore {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
	for key, value := range map[sharedtypes.CoreSettingsKey]any{sharedtypes.CoreSettingsKeyCalendarHeatmap: true, sharedtypes.CoreSettingsKeyCalendarMetric: "working_time"} {
		if err := coreCtx.CoreSettings.SetSetting(ctx, coreCtx.UserID, key, value); err != nil {
			t.Fatal(err)
		}
	}
	settings, err = coreCtx.CoreSettings.Get(ctx, coreCtx.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if !settings.CalendarHeatmap ||
		settings.CalendarMetric != sharedtypes.CalendarMetricWorkingTime {
		t.Fatalf("settings did not persist: %+v", settings)
	}
	if err := coreCtx.CoreSettings.SetSetting(ctx, coreCtx.UserID, sharedtypes.CoreSettingsKeyCalendarMetric, "invalid"); err != nil {
		t.Fatal(err)
	}
	settings, err = coreCtx.CoreSettings.Get(ctx, coreCtx.UserID)
	if err != nil || settings.CalendarMetric != sharedtypes.CalendarMetricFocusScore {
		t.Fatalf("invalid metric did not fall back: %+v, %v", settings, err)
	}
}
