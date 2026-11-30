package controller

import (
	"strings"
	"time"

	shareddatefmt "crona.work/shared/datefmt"
	sharedtypes "crona.work/shared/types"
	viewcalendar "crona.work/tui/internal/tui/views/calendar"
	viewtypes "crona.work/tui/internal/tui/views/types"

	"github.com/charmbracelet/lipgloss"
)

func PopulateSummaryCalendarPresentation(theme Theme, state State, today string) State {
	month := DialogMonth(state, today)
	selected := DialogDate(state, today)
	state.DateTitle = "Summary Calendar"
	state.DateHeader = selected.Format("Mon, Jan 2, 2006")
	state.DateMonth = month.Format("January 2006")
	state.DateGrid = renderSummaryCalendarGrid(theme, state, month, selected, today)
	return state
}

func renderSummaryCalendarGrid(
	theme Theme,
	state State,
	month, selected time.Time,
	today string,
) string {
	cellWidth := 7
	if state.Width > 0 && state.Width < 110 {
		cellWidth = 5
	}
	weekStart := sharedtypes.NormalizeWeekStart(state.DueDateWeekStart)
	weekdays := viewcalendar.WeekdayNames(weekStart)
	header := make([]string, len(weekdays))
	for i, weekday := range weekdays {
		// A box is cellWidth plus its two border cells; the name sits over the day number.
		header[i] = lipgloss.NewStyle().
			Width(cellWidth + 2).
			PaddingLeft(2).
			Render(weekday)
	}
	lines := []string{"    " + strings.Join(header, " ")}
	start := shareddatefmt.StartOfWeek(month, weekStart)
	todayDate, _ := time.Parse("2006-01-02", today)
	for week := 0; week < 6; week++ {
		cells := make([]string, 0, 7)
		for day := 0; day < 7; day++ {
			date := start.AddDate(0, 0, week*7+day)
			cells = append(
				cells,
				renderSummaryDayCell(theme, state, date, selected, todayDate, month, cellWidth),
			)
		}
		// Each cell is multiline. Joining the raw strings would concatenate their
		// newlines vertically, which collapses the grid into one column. Lip Gloss
		// joins corresponding lines horizontally and preserves the boxed layout.
		row := make([]string, 0, len(cells)*2-1)
		for i, cell := range cells {
			if i > 0 {
				row = append(row, " ")
			}
			row = append(row, cell)
		}
		rowStart := start.AddDate(0, 0, week*7)
		lines = append(lines, viewcalendar.WeekRowLines(
			theme.StyleDim.Render(viewcalendar.WeekLabel(rowStart, weekStart)),
			strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, row...), "\n"),
		)...)
	}
	return strings.Join(lines, "\n")
}

func renderSummaryDayCell(
	theme Theme,
	state State,
	date, selected, today, month time.Time,
	cellWidth int,
) string {
	return viewcalendar.DayBox(viewtypes.Theme{
		ColorDim: theme.ColorDim, ColorYellow: theme.ColorYellow, ColorCyan: theme.ColorCyan,
		ColorGreen: theme.ColorGreen, ColorRed: theme.ColorRed,
		StyleNormal: theme.StyleNormal, StyleDim: theme.StyleDim, StyleCursor: theme.StyleCursor,
	}, viewcalendar.ScoreSelection{
		AwayDates: state.DueDateAwayDates, Scores: state.CalendarScores,
		WorkedSeconds: state.CalendarWork, Heatmap: state.CalendarHeatmap, Metric: state.CalendarMetric,
	}, date, selected, today, month, cellWidth)
}

func containsDate(values []string, target string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == target {
			return true
		}
	}
	return false
}
