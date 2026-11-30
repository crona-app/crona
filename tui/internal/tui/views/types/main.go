// Package viewtypes defines themes, content state, and sizing types shared by renderers.
package viewtypes

import (
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/tui/scope"
	uistate "crona.work/tui/internal/tui/state"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	ColorBlue      lipgloss.Color
	ColorCyan      lipgloss.Color
	ColorGreen     lipgloss.Color
	ColorDullGreen lipgloss.Color
	ColorMagenta   lipgloss.Color
	ColorSubtle    lipgloss.Color
	ColorYellow    lipgloss.Color
	ColorRed       lipgloss.Color
	ColorDullRed   lipgloss.Color
	ColorOrange    lipgloss.Color
	ColorLavender  lipgloss.Color
	ColorDim       lipgloss.Color
	ColorWhite     lipgloss.Color

	StyleActive          lipgloss.Style
	StyleInactive        lipgloss.Style
	StylePaneTitle       lipgloss.Style
	StyleDim             lipgloss.Style
	StyleCursor          lipgloss.Style
	StyleHeader          lipgloss.Style
	StyleError           lipgloss.Style
	StyleSelected        lipgloss.Style
	StyleSelectedInverse lipgloss.Style
	StyleNormal          lipgloss.Style
}

type ContentState struct {
	CheckInHistory         []api.DailyCheckIn
	CheckInHistoryLoading  bool
	CheckInHistoryError    string
	CheckInHistoryReadOnly bool

	View               string
	Pane               string
	SelectedIssueAdhoc bool
	// BrowseScope is the Issues tab's scope tree selection; AllStreams and AllHabits feed it.
	BrowseScope         scope.Scope
	AllStreams          []api.Stream
	AllHabits           []api.HabitWithMeta
	ScopedHabits        []api.HabitWithMeta
	Width               int
	Height              int
	Cursors             map[string]int
	Filters             map[string]string
	Elapsed             int
	DashboardDate       string
	SummaryDate         string
	RollupStartDate     string
	RollupEndDate       string
	MomentumDate        string
	MomentumWindowDays  int
	WellbeingDate       string
	WellbeingWindowDays int
	// ReviewWindowDays days end on ReviewWindowEnd.
	ReviewWindowDays    int
	ReviewWindowEnd     string
	WeekStart           sharedtypes.WeekStart
	DefaultIssueSection string
	DailyTaskSection    string
	Tags                []api.Tag
	SessionHistoryTitle string
	SessionHistoryMeta  string
	HabitHistoryTitle   string
	HabitHistoryMeta    string
	RestModeActive      bool
	AwayModeActive      bool
	RestModeMessage     string
	RestModeDetail      string
	HistoricalAwayDate  string

	Repos             []api.Repo
	Streams           []api.Stream
	Issues            []api.Issue
	DailyIssues       []api.Issue
	DailyBacklogCount int
	DailyTaskCounts   map[string]int
	DailyHasIssues    bool
	// DailyPlannedIssues is the Planned section whatever tab is shown; the strip counts it.
	DailyPlannedIssues []api.Issue
	// DailyDetailFocus expands the selected item (enter) or summary (S/tab).
	// Otherwise wide screens show the compact preview above the day summary.
	DailyDetailFocus bool
	// ItemDetailActions enables contextual keys in interactive item details.
	ItemDetailActions bool
	// DailyDetailSummary keeps the expanded surface on the Day summary.
	DailyDetailSummary bool
	DailyDetailScroll  int
	// DailyPlanSelect makes the Day summary's plan list selectable (P on the focused summary);
	// DailyPlanCursor is the selected row in summary.PlanItems' order.
	DailyPlanSelect bool
	DailyPlanCursor int
	// WorkBreakdown is the shown day's worked time by DailyWorkGroup (or the drill's level),
	// nil while loading. DailyWorkSelect makes its rows selectable at DailyWorkCursor.
	WorkBreakdown   *api.TimeDistributionSummary
	DailyWorkSelect bool
	DailyWorkCursor int
	DailyWorkGroup  string
	// MomentumBucket is the selected momentum's chosen bucket, counted back from its latest;
	// MomentumBucketDetail is that bucket's contributors, nil while loading.
	MomentumBucket       int
	MomentumBucketDetail *api.MomentumDetail
	DailyWorkPath        []uistate.WorkCrumb
	// DailyIssueIndices and DailyHabitIndices are the model's text-filtered raw indices into
	// DailyIssues and DueHabits; the pane cursors are positions in these lists.
	DailyIssueIndices               []int
	DailyHabitIndices               []int
	Habits                          []api.Habit
	AllIssues                       []api.IssueWithMeta
	DefaultIssues                   []api.IssueWithMeta
	DueHabits                       []api.HabitDailyItem
	MomentumCards                   []api.MomentumCard
	DailySummary                    *api.DailyIssueSummary
	SummarySnapshot                 *api.SummarySnapshot
	DailyPlan                       *api.DailyPlan
	DailyCheckIn                    *api.DailyCheckIn
	MetricsRange                    []api.DailyMetricsDay
	MetricsRollup                   *api.MetricsRollup
	RollupMetricsRange              []api.DailyMetricsDay
	RollupMetricsRollup             *api.MetricsRollup
	MomentumMetricsRange            []api.DailyMetricsDay
	MomentumMetricsRollup           *api.MetricsRollup
	Streaks                         *api.StreakSummary
	DailyStreaks                    *api.StreakSummary
	DashboardWindow                 *api.DashboardWindowSummary
	DailyAlignment, WeeklyAlignment *api.DayAlignmentSummary
	ReviewAlignment                 []api.DayAlignmentDay
	DailyFocusScore                 *api.FocusScoreSummary
	WeeklyFocusScore                *api.FocusScoreSummary
	// ReviewScores are the window's focus scores by day; ReviewPrev is the window of the
	// same length just before it, for Review's comparison column.
	ReviewScores  []api.FocusScoreRangeDay
	ReviewPrev    *ReviewPrev
	GoalProgress  *api.GoalProgressSummary
	ExportAssets  *api.ExportAssetStatus
	ExportReports []api.ExportReportFile
	IssueSessions []api.Session
	// DetailSessions are the sessions of DetailSessionsIssueID, the issue Daily's detail pane
	// shows.
	DetailSessions        []api.SessionHistoryEntry
	DetailSessionsIssueID int64
	// DetailHabitHistory is the history of DetailHistoryHabitID, the habit the pane shows.
	DetailHabitHistory   []api.HabitCompletion
	DetailHistoryHabitID int64
	SessionHistory       []api.SessionHistoryEntry
	// SessionPreview is the selected session's loaded detail; ignore it when its ID differs.
	SessionPreview            *api.SessionDetail
	SessionPreviewFailed      bool
	HabitHistory              []api.HabitCompletion
	Ops                       []api.Op
	Context                   *api.ActiveContext
	Timer                     *api.TimerState
	Health                    *api.Health
	AlertStatus               *api.AlertStatus
	AlertReminders            []api.AlertReminder
	UpdateStatus              *api.UpdateStatus
	UpdateChecking            bool
	UpdateInstallAvailable    bool
	UpdateDiagnosticsExpanded bool
	SupportCursor             int
	UpdateCommand             string
	UpdateManualReason        string
	TUIExecutablePath         string
	KernelExecutablePath      string
	KernelInfo                *api.KernelInfo
	Settings                  *api.CoreSettings
}

func (s ContentState) AwayDates() []string {
	if s.Settings == nil {
		return nil
	}
	return s.Settings.AwayDates
}

// ReviewPrev is the window before Review's: its totals, plan and focus score.
type ReviewPrev struct {
	Alignment *api.DayAlignmentSummary
	Rollup    *api.MetricsRollup
	Window    *api.DashboardWindowSummary
	Focus     *api.FocusScoreSummary
}
