package summary

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	helperpkg "crona.work/tui/internal/tui/helpers"
	viewhelpers "crona.work/tui/internal/tui/views/helpers"
	types "crona.work/tui/internal/tui/views/types"
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

func alignmentWord(s *sharedtypes.DayAlignmentSummary) string {
	if s == nil {
		return "Loading"
	}
	if s.Score != nil {
		return fmt.Sprint(*s.Score)
	}
	switch s.Status {
	case sharedtypes.DayAlignmentAway:
		return "Away"
	case sharedtypes.DayAlignmentFuture:
		return "—"
	case sharedtypes.DayAlignmentPartial:
		return "Partial"
	default:
		return "Not assessed"
	}
}
func alignmentPercentColor(theme types.Theme, value *float64) lipgloss.Color {
	if value == nil {
		return theme.ColorDim
	}
	if *value >= 75 {
		return theme.ColorGreen
	}
	if *value >= 45 {
		return theme.ColorYellow
	}
	return theme.ColorRed
}

func alignmentColor(theme types.Theme, s *sharedtypes.DayAlignmentSummary) lipgloss.Color {
	if s == nil || s.Score == nil {
		return theme.ColorDim
	}
	value := float64(*s.Score)
	return alignmentPercentColor(theme, &value)
}

func alignmentPercentGauge(theme types.Theme, label string, value *float64) gauge {
	if value == nil {
		return gauge{label: label, value: "—", color: theme.ColorDim}
	}
	return gauge{
		label:    label,
		value:    fmt.Sprintf("%.0f%%", *value),
		fraction: *value / 100,
		color:    alignmentPercentColor(theme, value),
	}
}

// RenderAlignmentFacts explains nullable components without inferring breaks or work quality.
func RenderAlignmentFacts(
	theme types.Theme,
	s *sharedtypes.DayAlignmentSummary,
	width int,
) []string {
	if s == nil {
		return []string{theme.StyleDim.Render("Loading Day Alignment…")}
	}
	if s.Status == sharedtypes.DayAlignmentAway {
		return []string{theme.StyleDim.Render("Away · excluded from alignment")}
	}
	parts := []string{}
	if s.Provisional {
		parts = append(parts, "Today so far · finished sessions only")
	}
	for _, reason := range s.Reasons {
		switch reason {
		case sharedtypes.AlignmentNoWork:
			parts = append(parts, "no recorded work")
		case sharedtypes.AlignmentNoPlan:
			parts = append(parts, "no recorded plan")
		case sharedtypes.AlignmentMissingBoundaries:
			parts = append(parts, "configure start/end boundaries")
		case sharedtypes.AlignmentUnlocatedWork:
			parts = append(parts, "work timing incomplete")
		case sharedtypes.AlignmentOverlapCountedOnce:
			parts = append(parts, "overlapping time counted once")
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return joinWrapped(parts, theme.StyleDim.Render(" · "), width)
}
func renderAlignmentVitals(theme types.Theme, snapshot *api.SummarySnapshot, width int) []string {
	s := snapshot.Alignment
	fraction := 0.0
	if s.Score != nil {
		fraction = float64(*s.Score) / 100
	}
	gauges := []gauge{
		{
			label:    "Alignment",
			value:    alignmentWord(s),
			fraction: fraction,
			color:    alignmentColor(theme, s),
		},
		alignmentPercentGauge(theme, "Plan", s.PlanPercent),
		alignmentPercentGauge(theme, "Rhythm", s.RhythmPercent),
	}
	if m := snapshot.Metrics; m != nil {
		gauges = append(
			gauges,
			gauge{
				label: "Worked",
				value: helperpkg.FormatCompactDurationSeconds(m.WorkedSeconds),
				color: theme.ColorCyan,
			},
			issuesGauge(theme, snapshot.Plan, m),
			habitsGauge(theme, m),
		)
	}
	lines := renderGauges(theme, gauges, width)
	lines = append(lines, RenderAlignmentFacts(theme, s, width)...)
	if snapshot.AlignmentError != "" {
		lines = append(
			lines,
			theme.StyleError.Render("Could not load alignment: "+snapshot.AlignmentError),
		)
	}
	return lines
}
func alignmentDayLine(theme types.Theme, snapshot *api.SummarySnapshot, width int) string {
	s := snapshot.Alignment
	parts := []string{"Alignment " + alignmentWord(s)}
	if s.PlanPercent != nil {
		parts = append(parts, fmt.Sprintf("Plan %.0f%%", *s.PlanPercent))
	}
	if s.RhythmPercent != nil {
		parts = append(parts, fmt.Sprintf("Rhythm %.0f%%", *s.RhythmPercent))
	}
	if m := snapshot.Metrics; m != nil {
		parts = append(parts, "Worked "+helperpkg.FormatCompactDurationSeconds(m.WorkedSeconds))
	}
	return viewhelpers.TruncateANSI(" "+strings.Join(parts, " · "), width)
}
