package calendar

import (
	"fmt"
	"math"

	sharedtypes "crona.work/shared/types"

	"github.com/charmbracelet/lipgloss"
)

// dayValue returns the label and intensity: work is relative to eight hours (0–300),
// while focus scores use their existing 0–100 scale.
func (s ScoreSelection) dayValue(date string, width int, week bool) (string, float64, bool) {
	if sharedtypes.NormalizeCalendarMetric(s.Metric) == sharedtypes.CalendarMetricWorkingTime {
		seconds, ok := s.WorkedSeconds[date]
		minutes := max(0, seconds) / 60
		label := fmt.Sprintf("%dh%02dm", minutes/60, minutes%60)
		if !week && len(label) > width {
			label = fmt.Sprintf("%dh", (minutes+30)/60)
			if minutes < 60 {
				label = fmt.Sprintf("%dm", minutes)
			}
		}
		worked := min(24*3600, max(0, seconds))
		return label, float64(worked) * 100 / (8 * 3600), ok
	}
	if s.Alignment != nil || s.AlignmentError != "" {
		day, ok := s.Alignment[date]
		if ok && day.Status == sharedtypes.DayAlignmentAssessed && day.Score != nil {
			return fmt.Sprint(*day.Score), float64(*day.Score), true
		}
		return "—", 0, false
	}
	score, ok := s.Scores[date]
	return fmt.Sprint(score.Score), float64(score.Score), ok && score.HasData
}

// heatColor separates normal working time (green) from overtime (yellow to red).
func (s ScoreSelection) heatColor(intensity float64) lipgloss.Color {
	if sharedtypes.NormalizeCalendarMetric(s.Metric) != sharedtypes.CalendarMetricWorkingTime {
		return heatmapColor(intensity)
	}
	if intensity <= 100 {
		return blendHeatColor([3]int{21, 27, 25}, [3]int{45, 124, 82}, max(0, intensity)/100)
	}
	return blendHeatColor([3]int{117, 96, 22}, [3]int{135, 61, 67}, min(1, (intensity-100)/200))
}

// heatmapColor keeps focus scores on their red/yellow/green scale.
func heatmapColor(intensity float64) lipgloss.Color {
	value := min(100, max(0, intensity))
	if value <= 50 {
		return blendHeatColor([3]int{135, 61, 67}, [3]int{117, 96, 22}, value/50)
	}
	return blendHeatColor([3]int{117, 96, 22}, [3]int{45, 124, 82}, (value-50)/50)
}

func blendHeatColor(low, high [3]int, amount float64) lipgloss.Color {
	channel := func(index int) int {
		return int(math.Round(float64(low[index]) + float64(high[index]-low[index])*amount))
	}
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", channel(0), channel(1), channel(2)))
}
