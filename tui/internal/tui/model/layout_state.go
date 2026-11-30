package model

import (
	"strings"

	sharedtypes "crona.work/shared/types"
	versionpkg "crona.work/shared/version"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/tui/dialogs"
	dialogstate "crona.work/tui/internal/tui/dialogs/controller"
	helperpkg "crona.work/tui/internal/tui/helpers"
	layoutpkg "crona.work/tui/internal/tui/layout"
	selectionpkg "crona.work/tui/internal/tui/selection"
	uistate "crona.work/tui/internal/tui/state"
	"crona.work/tui/internal/tui/views/itemdetail"
	viewruntime "crona.work/tui/internal/tui/views/runtime"
	viewtypes "crona.work/tui/internal/tui/views/types"

	"github.com/charmbracelet/bubbles/textinput"
)

func (m Model) viewContentState(
	width, height int,
	snapshot selectionpkg.Snapshot,
	activeIssue *api.IssueWithMeta,
) viewtypes.ContentState {
	sessionIssueID := helperpkg.SessionHistoryScopeIssueID(m.timer)
	sessionIssue := activeIssue
	dailyIssues := selectionpkg.DailyScopedIssues(snapshot)
	dailyTaskCounts := map[string]int{
		"overdue": len(selectionpkg.DailySectionIssues(snapshot, uistate.DailyTaskSectionOverdue)),
		"upcoming": len(
			selectionpkg.DailySectionIssues(snapshot, uistate.DailyTaskSectionUpcoming),
		),
	}
	dailyBacklogCount := 0
	for _, issue := range snapshot.AllIssues {
		if sharedtypes.NormalizeIssueStatus(issue.Status) == sharedtypes.IssueStatusBacklog {
			dailyBacklogCount++
		}
	}
	defaultIssues := selectionpkg.DefaultScopedIssues(snapshot)
	dueHabits := selectionpkg.FilteredDueHabits(snapshot)
	if m.view == ViewHabitList {
		dueHabits = m.todayHabits
	}
	selectedIssue, hasSelectedIssue := selectionpkg.SelectedIssue(snapshot)
	state := viewtypes.ContentState{
		CheckInHistory:         m.checkInHistory,
		CheckInHistoryLoading:  m.checkInHistoryLoading,
		CheckInHistoryError:    m.checkInHistoryError,
		CheckInHistoryReadOnly: m.checkInHistoryReadOnly(),
		View:                   string(m.view),
		Pane:                   string(m.pane),
		SelectedIssueAdhoc:     hasSelectedIssue && selectedIssue.Adhoc,
		Width:                  width,
		Height:                 height,
		Elapsed:                m.elapsed,
		DashboardDate:          m.currentDate(),
		SummaryDate:            m.currentDate(),
		MomentumDate:           m.currentDate(),
		MomentumWindowDays:     m.currentMomentumWindowDays(),
		WellbeingDate:          m.currentDate(),
		WeekStart:              m.currentWeekStart(),
		DefaultIssueSection:    string(m.defaultIssueSection),
		DailyTaskSection:       string(m.dailyTaskSection),
		DailyDetailFocus:       m.dailyDetailFocus,
		DailyDetailSummary:     m.dailyDetailSummary,
		DailyDetailScroll:      m.dailyDetailScroll,
		DailyPlanSelect:        m.dailyPlanSelect,
		DailyPlanCursor:        m.planCursor(m.planItems()),
		WorkBreakdown:          m.workBreakdownShown(),
		DailyWorkSelect:        m.workSelect,
		DailyWorkCursor:        m.workCursor,
		MomentumBucket:         m.momentumBucket,
		MomentumBucketDetail:   m.momentumBucketShown(),
		DailyWorkGroup:         m.workGroup,
		DailyWorkPath:          m.workPath,
		SessionHistoryTitle:    helperpkg.SessionHistoryTitle(sessionIssueID, sessionIssue),
		SessionHistoryMeta:     helperpkg.SessionHistorySubtitle(sessionIssueID, sessionIssue),
		HabitHistoryTitle:      m.habitHistoryTitle,
		HabitHistoryMeta:       m.habitHistoryMeta,
		Cursors: map[string]int{
			"repos":          m.cursor[PaneRepos],
			"streams":        m.cursor[PaneStreams],
			"scope":          m.cursor[PaneScope],
			"issues":         m.cursor[PaneIssues],
			"habits":         m.cursor[PaneHabits],
			"habit_history":  m.cursor[PaneHabitHistory],
			"checkins":       m.cursor[PaneCheckIns],
			"momentum_cards": m.momentumCursorForView(),
			"sessions":       m.cursor[PaneSessions],
			"ops":            m.cursor[PaneOps],
			"export_reports": m.cursor[PaneExportReports],
			"config":         m.cursor[PaneConfig],
			"settings":       m.cursor[PaneSettings],
			"tags":           m.cursor[PaneTags],
			"alerts":         m.cursor[PaneAlerts],
		},
		Filters: map[string]string{
			"repos":          m.filters[PaneRepos],
			"streams":        m.filters[PaneStreams],
			"issues":         m.filters[PaneIssues],
			"habits":         m.filters[PaneHabits],
			"habit_history":  m.filters[PaneHabitHistory],
			"checkins":       m.filters[PaneCheckIns],
			"momentum_cards": m.filters[PaneMomentumCards],
			"sessions":       m.filters[PaneSessions],
			"ops":            m.filters[PaneOps],
			"export_reports": m.filters[PaneExportReports],
			"config":         m.filters[PaneConfig],
			"settings":       m.filters[PaneSettings],
			"tags":           m.filters[PaneTags],
			"alerts":         m.filters[PaneAlerts],
		},
		Repos:             m.repos,
		Streams:           m.streams,
		Issues:            m.issues,
		DailyIssues:       dailyIssues,
		DailyTaskCounts:   dailyTaskCounts,
		DailyBacklogCount: dailyBacklogCount,
		DailyHasIssues:    len(snapshot.AllIssues) > 0,
		DailyPlannedIssues: selectionpkg.DailySectionIssues(
			snapshot,
			DailyTaskSectionPlanned,
		),
		Habits:                m.habits,
		AllHabits:             m.allHabits,
		ScopedHabits:          selectionpkg.ScopedHabits(snapshot),
		AllStreams:            m.allStreams,
		BrowseScope:           m.browseScope,
		AllIssues:             m.allIssues,
		DefaultIssues:         defaultIssues,
		DueHabits:             dueHabits,
		MomentumCards:         m.momentumCards,
		DailySummary:          m.dailySummary,
		SummarySnapshot:       m.summarySnapshot,
		DailyPlan:             m.dailyPlan,
		Tags:                  m.tags,
		DailyCheckIn:          m.dailyCheckIn,
		MetricsRange:          m.metricsRange,
		MetricsRollup:         m.metricsRollup,
		RollupMetricsRange:    m.rollupMetricsRange,
		RollupMetricsRollup:   m.rollupMetricsRollup,
		MomentumMetricsRange:  m.momentumMetricsRange,
		MomentumMetricsRollup: m.momentumMetricsRollup,
		Streaks:               m.streaks,
		DailyStreaks:          m.dailyStreaks,
		DashboardWindow:       m.dashboardWindow,
		DailyFocusScore:       m.dailyFocusScore,
		DailyAlignment:        m.dailyAlignment, WeeklyAlignment: m.weeklyAlignment,
		WeeklyFocusScore:      m.weeklyFocusScore,
		GoalProgress:          m.goalProgress,
		ExportAssets:          m.exportAssets,
		ExportReports:         m.exportReports,
		IssueSessions:         m.issueSessions,
		DetailSessions:        m.detailSessions,
		DetailSessionsIssueID: m.detailSessionsIssueID,
		DetailHabitHistory:    m.detailHabitHistory,
		DetailHistoryHabitID:  m.detailHistoryHabitID,
		SessionHistory:        m.sessionHistory,
		SessionPreview:        m.sessionPreview,
		SessionPreviewFailed: m.sessionPreviewFailed != "" &&
			m.sessionPreviewFailed == m.selectedSessionID(),
		HabitHistory:              m.habitHistory,
		Ops:                       m.ops,
		Context:                   m.context,
		Timer:                     m.timer,
		Health:                    m.health,
		AlertStatus:               m.alertStatus,
		AlertReminders:            m.alertReminders,
		UpdateStatus:              m.updateStatus,
		UpdateChecking:            m.updateChecking,
		UpdateInstallAvailable:    m.selfUpdateInstallAvailable(),
		UpdateDiagnosticsExpanded: m.updateDiagnosticsExpanded,
		SupportCursor:             m.supportCursor,
		UpdateCommand: updateCommand(
			m.updateStatus,
			m.currentExecutablePath,
			kernelExecutablePath(m.kernelInfo),
		),
		UpdateManualReason:   m.selfUpdateUnsupportedReason(),
		TUIExecutablePath:    m.currentExecutablePath,
		KernelExecutablePath: kernelExecutablePath(m.kernelInfo),
		KernelInfo:           m.kernelInfo,
		Settings:             m.settings,
	}
	selectedDate := m.currentDate()
	state.RollupStartDate, state.RollupEndDate = m.reviewRange()
	if a := state.WeeklyAlignment; a != nil &&
		(a.StartDate != state.RollupStartDate || a.EndDate != state.RollupEndDate) {
		state.WeeklyAlignment = nil
	}
	if m.reviewCompareRange == state.RollupStartDate+".."+state.RollupEndDate {
		state.ReviewScores, state.ReviewPrev = m.reviewScores, m.reviewPrev
		state.ReviewAlignment = m.reviewAlignment
	}
	state.ReviewWindowDays, state.ReviewWindowEnd = m.reviewWindowDays, state.RollupEndDate
	if m.view == ViewDaily {
		state.DailyIssueIndices = selectionpkg.FilteredIndices(snapshot, PaneIssues)
		state.DailyHabitIndices = selectionpkg.FilteredIndices(snapshot, PaneHabits)
	}
	if viewruntime.HistoricalAwayDate(m.settings, selectedDate) {
		state.HistoricalAwayDate = selectedDate
	}
	restDate := m.currentLogicalDate()
	if active, away, detail := viewruntime.ProtectedRestMode(state.Settings, restDate); active {
		state.RestModeActive = true
		state.AwayModeActive = away
		state.RestModeDetail = detail
		state.RestModeMessage = viewruntime.RestModeMessage(restDate)
	}
	return state
}

func (m Model) dialogRenderState() dialogstate.State {
	state := m.dialogState()
	state.Width = m.width
	if m.dialog == "create_issue_default" || m.dialog == "create_habit" {
		state.RepoOptionLabels = optionLabels(
			dialogstate.DefaultRepoOptions(m.dialogInputs, m.repos),
		)
		state.StreamOptionLabels = optionLabels(
			dialogstate.DefaultStreamOptions(
				m.dialogInputs,
				m.dialogRepoIndex,
				m.repos,
				m.allIssues,
				m.streams,
				m.context,
			),
		)
		state.RepoSelectorLabel, state.StreamSelectorLabel = dialogstate.DefaultIssueDialogLabels(
			m.dialogInputs,
			m.dialogRepoIndex,
			m.dialogStreamIndex,
			m.repos,
			m.allIssues,
			m.streams,
			m.context,
		)
	}
	if m.dialog == "create_momentum" || m.dialog == "edit_momentum" {
		state.RepoSelectorLabel, state.StreamSelectorLabel = dialogstate.MomentumDialogLabels(
			[]textinput.Model{m.dialogMomentumRepoInput, m.dialogMomentumStreamInput},
			m.dialogRepoIndex,
			m.dialogStreamIndex,
			m.repos,
			m.allIssues,
			m.streams,
			m.context,
		)
	}
	if m.dialog == "checkout_context" {
		state.RepoOptionLabels = optionLabels(
			dialogstate.CheckoutRepoOptions(m.dialogInputs, m.repos),
		)
		state.StreamOptionLabels = optionLabels(
			dialogstate.CheckoutStreamOptions(
				m.dialogInputs,
				m.dialogRepoIndex,
				m.repos,
				m.allIssues,
				m.streams,
				m.context,
			),
		)
		state.RepoSelectorLabel, state.StreamSelectorLabel = dialogstate.CheckoutDialogLabels(
			m.dialogInputs,
			m.dialogRepoIndex,
			m.dialogStreamIndex,
			m.repos,
			m.allIssues,
			m.streams,
			m.context,
		)
	}
	if m.dialog == "pick_date" {
		state = dialogstate.PopulateDatePresentation(
			dialogControllerTheme(layoutpkg.DialogTheme()),
			state,
			m.currentDate(),
		)
		if state.Parent == "" {
			state.PenaltyHint = itemdetail.RescheduleHint(m.dailyPlan, state.IssueID)
			if itemdetail.RescheduleCarries(
				m.dailyPlan,
				state.IssueID,
				m.currentLogicalDate(),
				m.settings,
			) {
				state.DateTitle = "Carry Over To"
				state.PenaltyHint = "Worked on today, so this carries it over instead of postponing it."
			}
		}
	}
	if m.dialog == "summary_calendar" {
		state.CalendarAlignment = nil
		state.CalendarAlignmentError = ""
		state.CalendarScores = nil
		state.CalendarWork = nil
		if m.settings != nil {
			state.CalendarHeatmap = m.settings.CalendarHeatmap
			state.CalendarMetric = m.settings.CalendarMetric
		}
		if m.summarySnapshot != nil {
			state.CalendarAlignment = m.summarySnapshot.CalendarAlignment
			state.CalendarAlignmentError = m.summarySnapshot.CalendarAlignmentError
			state.CalendarScores = m.summarySnapshot.CalendarScores
			state.CalendarWork = m.summarySnapshot.CalendarWork
		}
		state = dialogstate.PopulateSummaryCalendarPresentation(
			dialogControllerTheme(layoutpkg.DialogTheme()),
			state,
			m.currentLogicalDate(),
		)
	}
	return state
}

func dialogControllerTheme(theme dialogs.Theme) dialogstate.Theme {
	return dialogstate.Theme{
		ColorCyan:      theme.ColorCyan,
		ColorYellow:    theme.ColorYellow,
		ColorRed:       theme.ColorRed,
		ColorGreen:     theme.ColorGreen,
		ColorDim:       theme.ColorDim,
		StylePaneTitle: theme.StylePaneTitle,
		StyleDim:       theme.StyleDim,
		StyleCursor:    theme.StyleCursor,
		StyleHeader:    theme.StyleHeader,
		StyleError:     theme.StyleError,
		StyleSelected:  theme.StyleSelected,
		StyleNormal:    theme.StyleNormal,
	}
}

func updateCommand(
	status *api.UpdateStatus,
	currentExecutablePath, kernelExecutablePath string,
) string {
	if status == nil {
		return ""
	}
	if command := strings.TrimSpace(status.UpdateCommand); command != "" {
		return command
	}
	switch installSourceFromPath(currentExecutablePath) {
	case sharedtypes.InstallSourceBrew:
		return "brew upgrade " + currentBrewFormula()
	case sharedtypes.InstallSourceScoop:
		if status != nil &&
			sharedtypes.NormalizeUpdateChannel(
				status.ReleaseChannel,
			) == sharedtypes.UpdateChannelBeta {
			return "scoop update crona-beta"
		}
		return "scoop update crona"
	case sharedtypes.InstallSourceNix:
		return nixUpdateCommand(status)
	case sharedtypes.InstallSourceGo:
		return versionpkg.GoInstallCommand()
	}
	switch installSourceFromPath(kernelExecutablePath) {
	case sharedtypes.InstallSourceBrew:
		return "brew upgrade " + currentBrewFormula()
	case sharedtypes.InstallSourceScoop:
		if status != nil &&
			sharedtypes.NormalizeUpdateChannel(
				status.ReleaseChannel,
			) == sharedtypes.UpdateChannelBeta {
			return "scoop update crona-beta"
		}
		return "scoop update crona"
	case sharedtypes.InstallSourceNix:
		return nixUpdateCommand(status)
	case sharedtypes.InstallSourceGo:
		return versionpkg.GoInstallCommand()
	}
	return ""
}

func currentBrewFormula() string {
	if versionpkg.IsBetaRelease() {
		return "crona-beta"
	}
	return "crona"
}

// optionLabels are the labels a dialog picker lists, in option order.
func optionLabels(options []dialogstate.SelectorOption) []string {
	labels := make([]string, len(options))
	for i, option := range options {
		labels[i] = option.Label
	}
	return labels
}
