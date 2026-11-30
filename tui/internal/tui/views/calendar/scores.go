package calendar

import (
	"fmt"
	"slices"
	"strings"
	"time"

	shareddatefmt "crona.work/shared/datefmt"
	sharedtypes "crona.work/shared/types"
	types "crona.work/tui/internal/tui/views/types"

	"github.com/charmbracelet/lipgloss"
)

// ScoreSelection supplies daily values and display preferences for the calendar.
type ScoreSelection struct {
	Alignment      map[string]sharedtypes.DayAlignmentDay
	AlignmentError string
	AnchorDate     string
	Today          string
	WeekStart      sharedtypes.WeekStart
	AwayDates      []string
	Scores         map[string]sharedtypes.FocusScoreRangeDay
	WorkedSeconds  map[string]int
	Metric         sharedtypes.CalendarMetric
	Heatmap        bool
}

// ScoreGrid is the Summary Calendar as the C dialog draws it: a box per day holding its
// number and focus score (green 75+, yellow 45-74, red under 45), away days marked, today's
// box yellow and the shown day's cyan. Over the grid sit the month, then the weekday names;
// the shown day's box carries its score, so the header doesn't repeat it. week keeps only the shown
// day's week. It returns nil when even the
// narrowest boxes do not fit width.
func ScoreGrid(theme types.Theme, selection ScoreSelection, width int, week bool) []string {
	anchor, ok := parseISODate(selection.AnchorDate)
	if !ok {
		return nil
	}
	today, ok := parseISODate(selection.Today)
	if !ok {
		today, _ = parseISODate(time.Now().Format("2006-01-02"))
	}
	cellWidth := 0
	for _, candidate := range []int{7, 5, 4} {
		if weekColumn+7*(candidate+2)+6 <= width {
			cellWidth = candidate
			break
		}
	}
	if cellWidth == 0 {
		return nil
	}
	monthStart := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, anchor.Location())
	weekStart := sharedtypes.NormalizeWeekStart(selection.WeekStart)
	gridStart := shareddatefmt.StartOfWeek(monthStart, weekStart)
	header := []string{}
	for _, name := range strings.Fields(compactWeekHeader(weekStart)) {
		header = append(header, lipgloss.NewStyle().Width(cellWidth+2).PaddingLeft(2).Render(name))
	}
	lines := []string{
		theme.StyleHeader.Render(monthStart.Format("January 2006")),
		strings.Repeat(" ", weekColumn) + theme.StyleDim.Render(strings.Join(header, " ")),
	}
	first, last := 0, 5
	if week {
		first = min(5, max(0, weekIndexForDate(monthStart, anchor, weekStart)))
		last = first
	}
	for row := first; row <= last; row++ {
		rowStart := gridStart.AddDate(0, 0, row*7)
		cells := make([]string, 0, 13)
		for day := range 7 {
			if day > 0 {
				cells = append(cells, " ")
			}
			cells = append(
				cells,
				DayBox(
					theme,
					selection,
					rowStart.AddDate(0, 0, day),
					anchor,
					today,
					monthStart,
					cellWidth,
				),
			)
		}
		lines = append(lines, WeekRowLines(theme.StyleDim.Render(WeekLabel(rowStart, weekStart)),
			strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, cells...), "\n"))...)
	}
	return lines
}

// DayBox renders a date over its selected metric, an away marker, or a loading placeholder.
func DayBox(
	theme types.Theme,
	selection ScoreSelection,
	date, anchor, today, month time.Time,
	cellWidth int,
) string {
	iso := date.Format("2006-01-02")
	away := slices.Contains(selection.AwayDates, iso)
	future := date.After(today)
	dayStyle := theme.StyleNormal
	if date.Month() != month.Month() || future {
		dayStyle = theme.StyleDim
	}
	if away {
		dayStyle = dayStyle.Foreground(theme.ColorGreen)
	}
	if sameDay(date, anchor) {
		dayStyle = theme.StyleCursor
	}
	value := theme.StyleDim.Render("—")
	text, intensity, hasData := selection.dayValue(iso, cellWidth-1, false)
	switch {
	case away:
		value = lipgloss.NewStyle().Foreground(theme.ColorGreen).Render(AwayLabel(cellWidth - 2))
	case hasData && !future:
		value = lipgloss.NewStyle().
			Foreground(scoreColor(theme, int(intensity))).
			Bold(true).
			Render(text)
	case selection.alignmentLoaded(iso):
		value = theme.StyleDim.Render("—")
	case !future && date.Month() == month.Month():
		value = theme.StyleDim.Render("…")
	}
	border := theme.ColorDim
	if sameDay(date, today) {
		border = theme.ColorYellow
	}
	if sameDay(date, anchor) {
		border = theme.ColorCyan
	}
	box := lipgloss.NewStyle()
	if selection.Heatmap && hasData && !future && !away {
		background := selection.heatColor(intensity)
		box = box.Background(background)
		dayStyle = dayStyle.Background(background).Foreground(lipgloss.Color("#ffffff"))
		value = lipgloss.NewStyle().
			Background(background).
			Foreground(lipgloss.Color("#ffffff")).
			Bold(true).
			Render(text)
	}
	if sharedtypes.NormalizeCalendarMetric(
		selection.Metric,
	) != sharedtypes.CalendarMetricWorkingTime {
		box = box.PaddingRight(1)
	}
	return box.
		Width(cellWidth).
		Height(2).
		PaddingLeft(1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Render(dayStyle.Render(fmt.Sprintf("%-2d", date.Day())) + "\n" + value)
}

// scoreColor is the band colour for a focus score.
func scoreColor(theme types.Theme, score int) lipgloss.Color {
	switch {
	case score >= 75:
		return theme.ColorGreen
	case score < 45:
		return theme.ColorRed
	default:
		return theme.ColorYellow
	}
}

// weekColumn is the week-number column before a boxed week: W45 and a gap.
const weekColumn = 4

// WeekRowLines puts a week's label beside its boxed row, on the day-number line, and pads
// the box's other lines to match.
func WeekRowLines(label string, row []string) []string {
	out := make([]string, len(row))
	for i, line := range row {
		cell := strings.Repeat(" ", weekColumn)
		if i == 1 {
			cell = label + " "
		}
		out[i] = cell + line
	}
	return out
}

// AwayLabel is "Away" cut to fit a box's inner width (its width less the side padding), so
// it never wraps: Away, Awy, then A.
func AwayLabel(inner int) string {
	switch {
	case inner >= 4:
		return "Away"
	case inner == 3:
		return "Awy"
	}
	return "A"
}

// ScoreWeek is the shown day's week on one line, each day its weekday, number and focus score
// in the score grid's colours: "Mo 9 23  Tu 10 —". The shown day is in the cursor style.
func ScoreWeek(theme types.Theme, selection ScoreSelection, width int) string {
	anchor, ok := parseISODate(selection.AnchorDate)
	if !ok {
		return ""
	}
	today, ok := parseISODate(selection.Today)
	if !ok {
		today, _ = parseISODate(time.Now().Format("2006-01-02"))
	}
	weekStart := sharedtypes.NormalizeWeekStart(selection.WeekStart)
	start := shareddatefmt.StartOfWeek(anchor, weekStart)
	names := strings.Fields(compactWeekHeader(weekStart))
	days := make([]string, 0, 7)
	compact := make([]string, 0, 7)
	dates := make([]string, 0, 7)
	for i := range 7 {
		date := start.AddDate(0, 0, i)
		iso := date.Format("2006-01-02")
		dayStyle := theme.StyleDim
		if sameDay(date, anchor) {
			dayStyle = theme.StyleCursor
		}
		value := theme.StyleDim.Render("—")
		compactValue := value
		text, intensity, hasData := selection.dayValue(iso, 0, true)
		switch {
		case slices.Contains(selection.AwayDates, iso):
			away := lipgloss.NewStyle().Foreground(theme.ColorGreen)
			value, compactValue = away.Render("away"), away.Render("A")
		case hasData && !date.After(today):
			style := lipgloss.NewStyle().Foreground(scoreColor(theme, int(intensity))).Bold(true)
			if selection.Heatmap {
				style = style.Background(selection.heatColor(intensity)).
					Foreground(lipgloss.Color("#ffffff"))
			}
			value = style.Render(text)
			compactText, _, _ := selection.dayValue(iso, 3, false)
			compactValue = style.Render(compactText)
		}
		days = append(days, dayStyle.Render(fmt.Sprintf("%s %d", names[i], date.Day()))+" "+value)
		compact = append(
			compact,
			dayStyle.Render(fmt.Sprintf("%s%d", names[i], date.Day()))+" "+compactValue,
		)
		dates = append(dates, dayStyle.Render(fmt.Sprint(date.Day()))+" "+compactValue)
	}
	for _, line := range []string{strings.Join(days, "  "), strings.Join(compact, " "), strings.Join(dates, "  ")} {
		if lipgloss.Width(line) <= width {
			return line
		}
	}
	return strings.Join(dates, " ")
}
