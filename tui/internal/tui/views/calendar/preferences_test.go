package calendar

import (
	"fmt"
	"strings"
	"testing"

	sharedtypes "crona.work/shared/types"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestWorkingTimeCalendarFitsNarrowBoxes(t *testing.T) {
	selection := ScoreSelection{
		AnchorDate:    "2026-05-20",
		Today:         "2026-05-27",
		Metric:        sharedtypes.CalendarMetricWorkingTime,
		WorkedSeconds: map[string]int{"2026-05-20": 9000, "2026-05-21": 0, "2026-05-22": 86400},
	}
	for _, width := range []int{80, 66, 54} {
		lines := ScoreGrid(testTheme(), selection, width, true)
		if len(lines) != 6 {
			t.Fatalf("width %d: duration wrapped: %v", width, lines)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > width {
				t.Fatalf("width %d exceeded: %s", width, line)
			}
		}
		text := ansi.Strip(strings.Join(lines, "\n"))
		if width == 80 && !strings.Contains(text, "2h30m") {
			t.Fatalf("missing duration: %s", text)
		}
	}
	if text := ansi.Strip(ScoreWeek(testTheme(), selection, 140)); !strings.Contains(
		text,
		"2h30m",
	) ||
		!strings.Contains(text, "0h00m") {
		t.Fatalf("week missing work: %s", text)
	}
}

func TestHeatmapCanBeDisabled(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(previous)
	selection := ScoreSelection{
		AnchorDate: "2026-05-20",
		Today:      "2026-05-27",
		Scores: map[string]sharedtypes.FocusScoreRangeDay{
			"2026-05-20": {HasData: true, Score: 82},
		},
	}
	plain := strings.Join(ScoreGrid(testTheme(), selection, 80, true), "\n")
	selection.Heatmap = true
	heat := strings.Join(ScoreGrid(testTheme(), selection, 80, true), "\n")
	if heat == plain {
		t.Fatal("heatmap preference did not affect rendering")
	}
	if ansi.Strip(heat) != ansi.Strip(plain) {
		t.Fatal("heatmap changed calendar content")
	}
}

func TestWorkingTimePreservesAwayFutureAndLoading(t *testing.T) {
	selection := ScoreSelection{
		Metric:        sharedtypes.CalendarMetricWorkingTime,
		Heatmap:       true,
		AwayDates:     []string{"2026-05-21"},
		WorkedSeconds: map[string]int{"2026-05-20": 9000, "2026-05-21": 9000, "2026-05-23": 9000},
	}
	anchor, _ := parseISODate("2026-05-20")
	today, _ := parseISODate("2026-05-22")
	for _, tc := range []struct{ date, want string }{{"2026-05-20", "2h30m"}, {"2026-05-21", "Away"}, {"2026-05-22", "…"}, {"2026-05-23", "—"}} {
		date, _ := parseISODate(tc.date)
		text := ansi.Strip(DayBox(testTheme(), selection, date, anchor, today, anchor, 7))
		if !strings.Contains(text, tc.want) {
			t.Fatalf("%s: want %s: %s", tc.date, tc.want, text)
		}
		if tc.date != "2026-05-20" && strings.Contains(text, "2h30m") {
			t.Fatalf("unexpected work value: %s", text)
		}
	}
}

func TestWorkingTimeWeekFitsCompactWidth(t *testing.T) {
	selection := ScoreSelection{
		AnchorDate:    "2026-05-20",
		Today:         "2026-05-27",
		Metric:        sharedtypes.CalendarMetricWorkingTime,
		WorkedSeconds: map[string]int{},
	}
	for day := 18; day <= 24; day++ {
		selection.WorkedSeconds[fmt.Sprintf("2026-05-%d", day)] = 9000
	}
	line := ScoreWeek(testTheme(), selection, 58)
	if ansi.StringWidth(line) > 58 {
		t.Fatalf("working-time week overflowed: %s", line)
	}
	for day := 18; day <= 24; day++ {
		if !strings.Contains(ansi.Strip(line), fmt.Sprint(day)) {
			t.Fatalf("missing day %d: %s", day, line)
		}
	}
}

func TestHeatmapDistinguishesShortWorkDays(t *testing.T) {
	selection := ScoreSelection{
		Metric: sharedtypes.CalendarMetricWorkingTime,
		WorkedSeconds: map[string]int{
			"short":  27 * 60,
			"medium": 67 * 60,
			"long":   166 * 60,
			"full":   8 * 3600,
			"over":   10 * 3600,
		},
	}
	colors := map[lipgloss.Color]bool{}
	for _, date := range []string{"short", "medium", "long", "full"} {
		_, intensity, _ := selection.dayValue(date, 7, false)
		color := selection.heatColor(intensity)
		if colors[color] {
			t.Fatalf("%s shares its heat color with a different work duration", date)
		}
		colors[color] = true
	}
	_, full, _ := selection.dayValue("full", 7, false)
	_, over, _ := selection.dayValue("over", 7, false)
	if selection.heatColor(full) == selection.heatColor(over) {
		t.Fatal("work beyond eight hours should move away from green")
	}
}

func TestWorkingTimeUsesHourMinuteLabels(t *testing.T) {
	for _, tc := range []struct {
		seconds int
		want    string
	}{{27 * 60, "0h27m"}, {67 * 60, "1h07m"}, {166 * 60, "2h46m"}, {0, "0h00m"}, {8 * 3600, "8h00m"}} {
		selection := ScoreSelection{
			Metric:        sharedtypes.CalendarMetricWorkingTime,
			WorkedSeconds: map[string]int{"day": tc.seconds},
		}
		label, _, _ := selection.dayValue("day", 6, false)
		if label != tc.want {
			t.Fatalf("%d seconds: got %s, want %s", tc.seconds, label, tc.want)
		}
	}
}

func TestWorkingTimeHeatmapUsesGreenThenYellowToRed(t *testing.T) {
	for _, tc := range []struct {
		seconds int
		want    lipgloss.Color
	}{
		{0, "#151b19"}, {4 * 3600, "#214c36"}, {8 * 3600, "#2d7c52"},
		{8*3600 + 1, "#756016"}, {16 * 3600, "#7e4f2d"}, {24 * 3600, "#873d43"}, {30 * 3600, "#873d43"},
	} {
		selection := ScoreSelection{
			Metric:        sharedtypes.CalendarMetricWorkingTime,
			WorkedSeconds: map[string]int{"day": tc.seconds},
		}
		_, intensity, _ := selection.dayValue("day", 7, false)
		if color := selection.heatColor(intensity); color != tc.want {
			t.Fatalf("%ds: color %s, want %s", tc.seconds, color, tc.want)
		}
	}
}
