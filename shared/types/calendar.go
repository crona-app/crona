package types

// CalendarMetric selects the daily value shown by TUI calendars.
type CalendarMetric string

const (
	CalendarMetricFocusScore  CalendarMetric = "focus_score"
	CalendarMetricWorkingTime CalendarMetric = "working_time"
)

// NormalizeCalendarMetric defaults unknown values to focus score.
func NormalizeCalendarMetric(value CalendarMetric) CalendarMetric {
	if value == CalendarMetricWorkingTime {
		return value
	}
	return CalendarMetricFocusScore
}
