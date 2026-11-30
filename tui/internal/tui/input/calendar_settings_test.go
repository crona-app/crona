package input

import (
	"testing"

	sharedtypes "crona.work/shared/types"
	uistate "crona.work/tui/internal/tui/state"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCalendarSettingsControls(t *testing.T) {
	for _, tc := range []struct {
		label string
		key   sharedtypes.CoreSettingsKey
		want  any
	}{
		{"Calendar Heatmap", sharedtypes.CoreSettingsKeyCalendarHeatmap, true},
		{"Calendar Metric", sharedtypes.CoreSettingsKeyCalendarMetric, sharedtypes.CalendarMetricWorkingTime},
	} {
		for _, dir := range []int{-1, 1} {
			t.Run(tc.label, func(t *testing.T) {
				settings := &sharedtypes.CoreSettings{}
				s := State{
					ActiveView: uistate.ViewSettings,
					Settings:   settings,
					Cursor: map[uistate.Pane]int{
						uistate.PaneSettings: settingsCursor(settings, tc.label),
					},
				}
				called := false
				deps := Deps{
					PatchSetting: func(key sharedtypes.CoreSettingsKey, value any, repoID, streamID int64, date string) tea.Cmd {
						called = true
						if key != tc.key || value != tc.want {
							t.Fatalf("patch %s = %v; want %s = %v", key, value, tc.key, tc.want)
						}
						return nil
					},
				}
				handleAdjustSelectedSetting(s, deps, dir)
				if !called {
					t.Fatal("setting did not patch")
				}
			})
		}
	}
}
