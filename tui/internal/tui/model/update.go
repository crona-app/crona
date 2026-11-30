package model

import (
	shareddto "crona.work/shared/dto"
	sharedposthog "crona.work/shared/posthog"
	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/logger"
	commands "crona.work/tui/internal/tui/commands"
	"crona.work/tui/internal/tui/dialogs"
	dialogstate "crona.work/tui/internal/tui/dialogs/controller"
	dispatchpkg "crona.work/tui/internal/tui/dispatch"
	helperpkg "crona.work/tui/internal/tui/helpers"
	inputpkg "crona.work/tui/internal/tui/input"
	layoutpkg "crona.work/tui/internal/tui/layout"
	selectionpkg "crona.work/tui/internal/tui/selection"
	dailyviews "crona.work/tui/internal/tui/views/daily"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type inputScope int

const (
	scopeShell inputScope = iota
	scopeDialog
	scopeSessionDetailOverlay
	scopeSessionContextOverlay
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	before, wasWide := m.selectedSessionID(), m.width >= 100
	beforeView := m.view
	if loaded, ok := msg.(commands.CheckInHistoryLoadedMsg); ok {
		return m.applyCheckInHistory(loaded), nil
	}
	if result, ok := msg.(commands.CheckInHistoryMutationMsg); ok {
		if result.Err != nil {
			return m.withStatus(helperpkg.ErrorMessage(result.Err), true), nil
		}
		m.checkInHistoryStale = true
		load := m.syncCheckInHistory(false)
		return m, batchCmds(
			load,
			commands.LoadWellbeingDay(m.client, m.currentDate()),
			commands.LoadSummarySnapshot(m.client, m.currentDate()),
			commands.RequestRollupRefresh(),
		)
	}
	if event, ok := msg.(commands.KernelEventMsg); ok {
		switch event.Event.Type {
		case "checkin.updated", "checkin.deleted":
			m.checkInHistoryStale = true
		case "habit.completed", "habit.uncompleted":
			m.detailHistoryHabitID = 0
		case "session.history_changed":
			m.detailSessionsIssueID = 0
		}
	}
	if loaded, ok := msg.(commands.DetailIssueHistoryLoadedMsg); ok {
		if loaded.IssueID == m.detailSessionsIssueID &&
			loaded.Generation == m.detailSessionsGeneration {
			m.detailSessions = loaded.Sessions
		}
		return m.refreshItemDetailDialog(), nil
	}
	if loaded, ok := msg.(commands.DetailHabitHistoryLoadedMsg); ok {
		if loaded.HabitID == m.detailHistoryHabitID &&
			loaded.Generation == m.detailHabitHistoryGeneration {
			m.detailHabitHistory = loaded.Completions
		}
		return m.refreshItemDetailDialog(), nil
	}
	next, cmd := m.update(msg)
	if model, ok := next.(Model); ok {
		if load := model.syncCheckInHistory(beforeView != model.view); load != nil {
			cmd = tea.Batch(cmd, load)
		}
		model = model.refreshCheckInModal()
		if load := model.syncDetailSessions(); load != nil {
			cmd = tea.Batch(cmd, load)
		}
		model = model.refreshItemDetailDialog()
		if tick := model.sessionPreviewTick(before, wasWide); tick != nil {
			cmd = tea.Batch(cmd, tick)
		}
		if model.view == ViewReview && model.reviewStale {
			model.reviewStale = false
			cmd = tea.Batch(cmd, model.reloadReview())
		}
		return model.withTerminalTitle(cmd)
	}
	return next, cmd
}

// syncDetailSessions loads history for the item in a visible Work pane, expanded Daily
// pane, or item dialog.
// Selection changes clear the old history, and replies are matched to the current item.
func (m *Model) syncDetailSessions() tea.Cmd {
	itemModal := m.isItemDetailDialog()
	workPane := m.workDetailPaneShown()
	snapshot := m.selectionSnapshot()
	if workPane && m.pane == PaneScope {
		if m.view == ViewDefault {
			snapshot.Pane = PaneIssues
		} else {
			snapshot.Pane = PaneHabits
		}
	}
	if (m.view == ViewDaily && m.dailyDetailFocus && !m.dailyDetailSummary) || itemModal {
		total := m.listLen(m.pane)
		m.clamp(m.pane, total)
		if total == 0 {
			m.dailyDetailFocus, m.dailyDetailScroll = false, 0
			if itemModal {
				*m = m.withDialogState(dialogstate.Close(m.dialogState()))
				itemModal = false
			}
		}
	}
	var id int64
	if snapshot.Pane == PaneIssues &&
		((m.view == ViewDaily && m.dailyDetailFocus && !m.dailyDetailSummary) || itemModal || workPane) {
		if issue, ok := selectionpkg.SelectedIssue(snapshot); ok {
			id = issue.ID
		}
	}
	var cmds []tea.Cmd
	if id != m.detailSessionsIssueID {
		m.detailSessionsGeneration++
		if id != 0 {
			m.dailyDetailScroll = 0
		}
		m.detailSessionsIssueID, m.detailSessions = id, nil
		if id != 0 && m.client != nil {
			cmds = append(
				cmds,
				commands.LoadDetailIssueHistory(m.client, id, m.detailSessionsGeneration),
			)
		}
	}
	var habitID int64
	if snapshot.Pane == PaneHabits &&
		((m.view == ViewDaily && m.dailyDetailFocus && !m.dailyDetailSummary) || itemModal || workPane) {
		if habit, ok := selectionpkg.SelectedDailyHabit(snapshot); ok {
			habitID = habit.ID
		} else if habit, ok := selectionpkg.SelectedHabit(snapshot); ok {
			habitID = habit.ID
		}
	}
	if habitID != m.detailHistoryHabitID {
		m.detailHabitHistoryGeneration++
		if habitID != 0 {
			m.dailyDetailScroll = 0
		}
		m.detailHistoryHabitID, m.detailHabitHistory = habitID, nil
		if habitID != 0 && m.client != nil {
			cmds = append(
				cmds,
				commands.LoadDetailHabitHistory(m.client, habitID, m.detailHabitHistoryGeneration),
			)
		}
	}
	return tea.Batch(cmds...)
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if result, ok := msg.(formSubmissionResult); ok {
		return m.applyFormSubmission(result)
	}
	if status, ok := msg.(statusMessage); ok {
		cmd := m.setStatus(status.message, status.isError)
		return m, cmd
	}
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "esc" && m.errorNotice != "" {
		m.errorNotice = ""
		if m.statusErr {
			m.statusMsg = ""
			m.statusErr = false
			m.statusSeq++
		}
		return m, nil
	}

	if next, cmd, ok := m.handleSessionPreview(msg); ok {
		return next, cmd
	}
	if key, ok := msg.(tea.KeyMsg); ok {
		logger.Infof(
			"tui key msg: key=%q view=%s pane=%s dialog=%q help=%t session_detail=%t session_context=%t",
			key.String(),
			m.view,
			m.pane,
			m.dialog,
			m.helpOpen,
			m.sessionDetailOpen,
			m.sessionContextOpen,
		)
		touch := m.timerActivityTouchCmd(time.Now())
		if key.String() == "ctrl+c" {
			logger.Infof("tui key route: quit")
			m.stopEventStream()
			return m, tea.Quit
		}
		switch m.activeInputScope() {
		case scopeDialog:
			logger.Infof("tui key route: dialog")
			next, cmd := m.updateDialog(key)
			if model, ok := next.(Model); ok {
				logger.Infof(
					"tui key route result: dialog next_view=%s next_pane=%s next_dialog=%q",
					model.view,
					model.pane,
					model.dialog,
				)
			}
			return next, batchCmds(touch, cmd)
		case scopeSessionDetailOverlay:
			logger.Infof("tui key route: session_detail_overlay")
			next, cmd := m.updateSessionDetailOverlay(key)
			return next, batchCmds(touch, cmd)
		case scopeSessionContextOverlay:
			logger.Infof("tui key route: session_context_overlay")
			next, cmd := m.updateSessionContextOverlay(key)
			return next, batchCmds(touch, cmd)
		case scopeShell:
			if next, cmd, handled := m.handleCheckInHistoryKey(key); handled {
				return next, batchCmds(touch, cmd)
			}
			logger.Infof("tui key route: input")
			state, cmd := inputpkg.Handle(m.inputState(), key, m.inputDeps())
			logger.Infof(
				"tui key route result: input next_view=%s next_pane=%s dialog=%q",
				state.ActiveView,
				state.ActivePane,
				state.Dialog,
			)
			next := m.applyInputState(state)
			if next.dailyDetailFocus && next.dailyDetailScroll > 0 {
				next.dailyDetailScroll = min(next.dailyDetailScroll, dailyviews.DetailScrollLimit(
					layoutpkg.ViewTheme(), next.detailContentState(next.selectionSnapshot()),
				))
			}
			cmd = batchCmds(cmd, next.issuesTransitionRefresh(m.view))
			next, workCmd := next.ensureWorkBreakdown(false)
			next, bucketCmd := next.ensureMomentumBucket()
			return next, batchCmds(touch, cmd, workCmd, bucketCmd)
		}
	}
	switch msg := msg.(type) {
	case commands.TodayHabitsLoadedMsg:
		if msg.Date == m.currentLogicalDate() {
			m.todayHabits = msg.Habits
		}
		return m, nil
	case commands.IssueCreatedMsg:
		refresh := tea.Batch(
			commands.LoadRepos(m.client),
			commands.LoadStreams(m.client, msg.RepoID),
			commands.LoadIssuesSelecting(m.client, msg.StreamID, msg.Issue.ID),
			commands.LoadAllIssuesSelecting(m.client, msg.Issue.ID),
			commands.LoadDailySummary(m.client, ""),
			commands.RequestRollupRefresh(),
		)
		switch msg.FollowUp {
		case dialogstate.IssueCreateFollowUpMore:
			return m.withDialogState(m.dialogSnapshot().OpenCreateIssueDefaultForPath(
				msg.RepoID, msg.StreamID, msg.RepoName, msg.StreamName,
			)), refresh
		case dialogstate.IssueCreateFollowUpFocus:
			return m.openStartTimerDialog(msg.RepoID, msg.StreamID, msg.Issue.ID,
				msg.Issue.Title, msg.Issue.EstimateMinutes, msg.Issue.WorkedSeconds), refresh
		case dialogstate.IssueCreateFollowUpAdhoc:
			commitMessage := msg.CommitMessage
			issueID, repoID, streamID := msg.Issue.ID, msg.RepoID, msg.StreamID
			payload := shareddto.EndSessionRequest{
				CommitMessage:   &commitMessage,
				AdhocResolution: sharedtypes.AdhocSessionResolutionAttach,
				IssueID:         &issueID,
				RepoID:          &repoID,
				StreamID:        &streamID,
			}
			endCmd := m.dialogActionCmd(dialogstate.Action{
				Kind: "end_session", StreamID: streamID, Payload: payload,
			})
			statusCmd := m.setStatus("Issue created; finishing session…", false)
			return m, tea.Batch(refresh, statusCmd, endCmd)
		default:
			return m, refresh
		}
	case commands.CaptureParsedMsg:
		state := m.dialogState()
		if state.Kind != "capture_issues" {
			return m, nil
		}
		if len(msg.Proposals) == 0 {
			state.ErrorMessage = "No `- ` lines to import"
			return m.withDialogState(state), nil
		}
		return m.withDialogState(dialogstate.OpenCaptureReview(state, msg.Text, msg.Proposals)), nil
	case commands.CaptureImportedMsg:
		if m.dialogState().Kind == "capture_review" {
			m = m.withDialogState(dialogstate.Close(m.dialogState()))
		}
		status := "Imported " + pluralIssues(len(msg.Issues))
		if msg.Left > 0 {
			status += fmt.Sprintf(" · %d left pending", msg.Left)
		}
		return m, tea.Batch(
			m.setStatus(status, false),
			commands.LoadRepos(m.client),
			commands.LoadAllIssues(m.client),
			commands.LoadDailySummary(m.client, ""),
			commands.RequestRollupRefresh(),
		)
	case commands.IssueActionPreflightClearMsg:
		switch msg.Mode {
		case commands.IssueActionModeManual:
			return m.openManualSessionFromIssue(
				msg.Target.RepoID,
				msg.Target.StreamID,
				msg.Target.IssueID,
			), nil
		default:
			return m.openFocusSessionFromIssue(
				msg.Target.RepoID,
				msg.Target.StreamID,
				msg.Target.IssueID,
			), nil
		}
	case commands.MomentumBucketLoadedMsg:
		if msg.Key == m.momentumBucketWant {
			m.momentumBucketDetail, m.momentumBucketKey = msg.Detail, msg.Key
		}
		return m, nil
	case commands.DayAlignmentLoadedMsg:
		if msg.Generation != m.client.AlignmentGeneration() {
			return m, nil
		}
		if msg.WindowDays == 1 {
			if msg.Start != m.currentDate() || msg.End != m.currentDate() {
				return m, nil
			}
			m.dailyAlignment = msg.Summary
		} else {
			start, end := m.reviewRange()
			if msg.Start != start || msg.End != end {
				return m, nil
			}
			m.weeklyAlignment = msg.Summary
		}
		if msg.Err != nil {
			return m, m.setStatus("Load Day Alignment: "+msg.Err.Error(), true)
		}
		return m, nil
	case commands.SummarySnapshotLoadedMsg:
		if msg.Snapshot == nil || msg.Snapshot.Date != m.currentDate() || msg.Snapshot.AlignmentGeneration != m.client.AlignmentGeneration() {
			return m, nil
		}
		// Keep the calendar scores already loaded, then refresh the shown month's, which
		// Today's calendar pane shows.
		if m.summarySnapshot != nil && msg.Snapshot.CalendarScores == nil {
			msg.Snapshot.CalendarScores = m.summarySnapshot.CalendarScores
		}
		if m.summarySnapshot != nil && msg.Snapshot.CalendarWork == nil {
			msg.Snapshot.CalendarWork = m.summarySnapshot.CalendarWork
		}
		if m.summarySnapshot != nil {
			for date, day := range m.summarySnapshot.CalendarAlignment {
				if _, ok := msg.Snapshot.CalendarAlignment[date]; !ok {
					if msg.Snapshot.CalendarAlignment == nil {
						msg.Snapshot.CalendarAlignment = map[string]api.DayAlignmentDay{}
					}
					msg.Snapshot.CalendarAlignment[date] = day
				}
			}
		}
		m.summarySnapshot = msg.Snapshot
		// A fresh snapshot means the day's work may have changed too.
		m, workCmd := m.ensureWorkBreakdown(true)
		start, end := monthBounds(msg.Snapshot.Date)
		if start == "" {
			return m, workCmd
		}
		return m, batchCmds(workCmd, commands.LoadSummaryCalendarScores(m.client, start, end))
	case commands.ReviewCompareLoadedMsg:
		start, end := m.reviewRange()
		if msg.Start == start && msg.End == end && msg.Generation == m.client.AlignmentGeneration() {
			prev := msg.Prev
			m.reviewScores, m.reviewPrev, m.reviewCompareRange = msg.Scores, &prev, start+".."+end
			m.reviewAlignment = msg.Alignment
		}
		return m, nil
	case commands.WorkBreakdownLoadedMsg:
		if msg.Key == m.workWantKey {
			m.workBreakdown, m.workBreakdownKey = msg.Summary, msg.Key
			m.workCursor = min(m.workCursor, max(0, len(m.workRows())-1))
		}
		return m, nil
	case commands.SummaryCalendarScoresLoadedMsg:
		if m.summarySnapshot == nil || msg.Generation != m.client.AlignmentGeneration() {
			return m, nil
		}
		if m.summarySnapshot.CalendarAlignment == nil {
			m.summarySnapshot.CalendarAlignment = map[string]api.DayAlignmentDay{}
		}
		for _, day := range msg.Alignment {
			m.summarySnapshot.CalendarAlignment[day.Date] = day
		}
		m.summarySnapshot.CalendarAlignmentError = ""
		if msg.AlignmentErr != nil {
			m.summarySnapshot.CalendarAlignmentError = msg.AlignmentErr.Error()
		}
		if m.summarySnapshot.CalendarScores == nil {
			m.summarySnapshot.CalendarScores = map[string]api.FocusScoreRangeDay{}
		}
		for _, score := range msg.Scores {
			m.summarySnapshot.CalendarScores[score.Date] = score
		}
		if m.summarySnapshot.CalendarWork == nil {
			m.summarySnapshot.CalendarWork = map[string]int{}
		}
		for _, day := range msg.Metrics {
			m.summarySnapshot.CalendarWork[day.Date] = day.WorkedSeconds
		}
		return m, nil
	case commands.DailyCheckInLoadedMsg:
		if msg.Date == m.currentDate() && !msg.RequestedAt.Before(m.dailyCheckInWatermark) {
			m.dailyCheckIn = msg.CheckIn
			m.dailyCheckInWatermark = msg.RequestedAt
		}
		return m, nil
	case commands.DailyCheckInSavedMsg:
		date := m.currentDate()
		if msg.CheckIn != nil && msg.CheckIn.Date == date && !msg.CompletedAt.Before(m.dailyCheckInWatermark) {
			m.dailyCheckIn = msg.CheckIn
			m.dailyCheckInWatermark = msg.CompletedAt
		}
		m.checkInHistoryStale = true
		return m, tea.Batch(commands.LoadWellbeing(m.client, date), commands.LoadSummarySnapshot(m.client, date))
	case commands.IssueReadyForFocusMsg:
		return m.completeFocusRecovery(msg.IssueID, false)
	}
	state, cmd, handled := dispatchpkg.HandleMessage(
		m.dispatchMessageState(),
		msg,
		m.dispatchMessageDeps(),
	)
	if handled {
		next := m.applyDispatchMessageState(state)
		if _, ok := msg.(commands.MomentumRangeLoadedMsg); ok {
			next.momentumBucketGeneration++
			next.momentumBucketWant, next.momentumBucketKey = "", ""
			next.momentumBucketDetail = nil
		}
		if _, ok := msg.(commands.AllStreamsLoadedMsg); ok {
			next.reconcileBrowseScope()
		}
		next.momentumBucket = next.clampMomentumBucket(next.momentumBucket)
		next, bucketCmd := next.ensureMomentumBucket()
		return next, batchCmds(cmd, bucketCmd)
	}
	return m, nil
}

func (m Model) activeInputScope() inputScope {
	switch {
	case m.dialog != "":
		return scopeDialog
	case m.sessionDetailOpen:
		return scopeSessionDetailOverlay
	case m.sessionContextOpen:
		return scopeSessionContextOverlay
	default:
		return scopeShell
	}
}

func (m *Model) timerActivityTouchCmd(now time.Time) tea.Cmd {
	if m.client == nil ||
		m.timer == nil ||
		m.timer.State == "idle" ||
		m.timer.State == "ready" ||
		m.timer.State == "expired" {
		return nil
	}
	if !m.lastTimerActivityTouch.IsZero() && now.Sub(m.lastTimerActivityTouch) < time.Minute {
		return nil
	}
	m.lastTimerActivityTouch = now
	return commands.TouchTimerActivity(m.client)
}

func batchCmds(cmds ...tea.Cmd) tea.Cmd {
	filtered := make([]tea.Cmd, 0, len(cmds))
	for _, cmd := range cmds {
		if cmd != nil {
			filtered = append(filtered, cmd)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return tea.Batch(filtered...)
}

func (m Model) updateDialog(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.formSubmission != nil {
		if msg.String() == "esc" {
			m.formSubmission = nil
			return m.withDialogState(dialogstate.Close(m.dialogState())), nil
		}
		return m, nil
	}

	if next, cmd, handled := m.handleCheckInHistoryKey(msg); handled {
		return next, cmd
	}
	if next, cmd, handled := m.updateItemDetailDialog(msg); handled {
		return next, cmd
	}
	state, action, status := m.dialogSnapshot().Update(msg)
	if status != "" {
		state.ErrorMessage = status
		return m.withDialogState(state), nil
	}
	state.ErrorMessage = ""
	state = dialogs.ClampViewScroll(layoutpkg.DialogTheme(), state)
	next := m.withDialogState(state)
	if action == nil {
		return next, nil
	}
	handled, cmd := next.handleDialogAction(next, *action)
	return m.submitForm(handled, *action, cmd)
}

func (m Model) dispatchMessageState() dispatchpkg.MessageState {
	var selectedHabitHistoryID *int64
	if entry, ok := selectionpkg.SelectedHabitHistoryEntry(m.selectionSnapshot()); ok {
		selectedHabitHistoryID = &entry.ID
	}
	return dispatchpkg.MessageState{
		Width:                   m.width,
		Height:                  m.height,
		View:                    m.view,
		Pane:                    m.pane,
		DailyTaskSection:        m.dailyTaskSection,
		DefaultIssueSection:     m.defaultIssueSection,
		BrowseScope:             m.browseScope,
		Date:                    m.date,
		ReviewWindowDays:        m.reviewWindowDays,
		ReviewWindowEnd:         m.reviewWindowEnd,
		Cursor:                  m.cursor,
		Filters:                 m.filters,
		TagFiltersRestored:      m.tagFiltersRestored,
		Repos:                   m.repos,
		Streams:                 m.streams,
		Issues:                  m.issues,
		Habits:                  m.habits,
		AllHabits:               m.allHabits,
		AllStreams:              m.allStreams,
		HabitStreakDefs:         m.habitStreakDefs,
		MomentumCards:           m.momentumCards,
		AllIssues:               m.allIssues,
		DueHabits:               m.dueHabits,
		DailySummary:            m.dailySummary,
		DailyPlan:               m.dailyPlan,
		Tags:                    m.tags,
		MomentumWindowDays:      m.currentMomentumWindowDays(),
		DailyCheckIn:            m.dailyCheckIn,
		MetricsRange:            m.metricsRange,
		MetricsRollup:           m.metricsRollup,
		RollupMetricsRange:      m.rollupMetricsRange,
		RollupMetricsRollup:     m.rollupMetricsRollup,
		MomentumMetricsRange:    m.momentumMetricsRange,
		MomentumMetricsRollup:   m.momentumMetricsRollup,
		Streaks:                 m.streaks,
		DailyStreaks:            m.dailyStreaks,
		DashboardWindow:         m.dashboardWindow,
		DailyFocusScore:         m.dailyFocusScore,
		WeeklyFocusScore:        m.weeklyFocusScore,
		GoalProgress:            m.goalProgress,
		ExportAssets:            m.exportAssets,
		ExportReports:           m.exportReports,
		IssueSessions:           m.issueSessions,
		SessionHistory:          m.sessionHistory,
		HabitHistory:            m.habitHistory,
		SelectedHabitHistoryID:  selectedHabitHistoryID,
		HabitHistoryTitle:       m.habitHistoryTitle,
		HabitHistoryMeta:        m.habitHistoryMeta,
		SessionDetail:           m.sessionDetail,
		SessionDetailOpen:       m.sessionDetailOpen,
		SessionDetailY:          m.sessionDetailY,
		SessionContextOpen:      m.sessionContextOpen,
		SessionContextY:         m.sessionContextY,
		Ops:                     m.ops,
		Context:                 m.context,
		Timer:                   m.timer,
		Health:                  m.health,
		AlertStatus:             m.alertStatus,
		AlertReminders:          m.alertReminders,
		UpdateStatus:            m.updateStatus,
		UpdateChecking:          m.updateChecking,
		Settings:                m.settings,
		KernelInfo:              m.kernelInfo,
		Elapsed:                 m.elapsed,
		TimerTickSeq:            m.timerTickSeq,
		PendingEvents:           m.pendingEvents,
		EventFlushScheduled:     m.eventFlushScheduled,
		StatusMsg:               m.statusMsg,
		ErrorNotice:             m.errorNotice,
		StatusSeq:               m.statusSeq,
		StatusErr:               m.statusErr,
		Dialog:                  m.dialog,
		DialogErrorMessage:      m.dialogErrorMessage,
		DialogDeleteID:          m.dialogDeleteID,
		DialogRepoID:            m.dialogRepoID,
		DialogStreamID:          m.dialogStreamID,
		DialogIssueID:           m.dialogIssueID,
		DialogChoiceItems:       m.dialogChoiceItems,
		DialogChoiceValues:      m.dialogChoiceValues,
		DialogChoiceDetails:     m.dialogChoiceDetails,
		DialogChoiceGroups:      m.dialogChoiceGroups,
		DialogChoiceCurrent:     m.dialogChoiceCurrent,
		DialogChoiceCursor:      m.dialogChoiceCursor,
		DialogProcessing:        m.dialogProcessing,
		DialogProcessingLabel:   m.dialogProcessingLabel,
		DialogViewTitle:         m.dialogViewTitle,
		DialogViewName:          m.dialogViewName,
		DialogViewMeta:          m.dialogViewMeta,
		DialogViewBody:          m.dialogViewBody,
		DialogViewPath:          m.dialogViewPath,
		DialogSupportBundlePath: m.dialogSupportBundlePath,
		OpsLimit:                m.opsLimit,
		OpsLimitPinned:          m.opsLimitPinned,
	}
}

func (m Model) applyDispatchMessageState(state dispatchpkg.MessageState) Model {
	prevTimerExpired := m.timer != nil && m.timer.State == "expired"
	m.width = state.Width
	m.height = state.Height
	m.view = state.View
	m.pane = state.Pane
	m.cursor = state.Cursor
	if m.cursor == nil {
		m.cursor = map[Pane]int{}
	}
	m.filters = state.Filters
	m.tagFiltersRestored = state.TagFiltersRestored
	m.repos = state.Repos
	m.streams = state.Streams
	m.issues = state.Issues
	m.habits = state.Habits
	m.allHabits = state.AllHabits
	m.allStreams = state.AllStreams
	m.habitStreakDefs = state.HabitStreakDefs
	m.momentumCards = state.MomentumCards
	m.allIssues = state.AllIssues
	m.dueHabits = state.DueHabits
	m.dailySummary = state.DailySummary
	m.dailyPlan = state.DailyPlan
	m.tags = state.Tags
	m.date = state.Date
	m.reviewWindowDays = state.ReviewWindowDays
	m.reviewWindowEnd = state.ReviewWindowEnd
	m = m.anchorReviewWindow()
	m.momentumWindowDays = state.MomentumWindowDays
	m.dailyCheckIn = state.DailyCheckIn
	m.metricsRange = state.MetricsRange
	m.metricsRollup = state.MetricsRollup
	m.rollupMetricsRange = state.RollupMetricsRange
	m.rollupMetricsRollup = state.RollupMetricsRollup
	m.momentumMetricsRange = state.MomentumMetricsRange
	m.momentumMetricsRollup = state.MomentumMetricsRollup
	m.streaks = state.Streaks
	m.dailyStreaks = state.DailyStreaks
	m.dashboardWindow = state.DashboardWindow
	m.dailyFocusScore = state.DailyFocusScore
	m.weeklyFocusScore = state.WeeklyFocusScore
	m.goalProgress = state.GoalProgress
	m.exportAssets = state.ExportAssets
	m.exportReports = state.ExportReports
	m.issueSessions = state.IssueSessions
	m.sessionHistory = state.SessionHistory
	m.habitHistory = state.HabitHistory
	m.habitHistoryTitle = state.HabitHistoryTitle
	m.habitHistoryMeta = state.HabitHistoryMeta
	m.sessionDetail = state.SessionDetail
	m.sessionDetailOpen = state.SessionDetailOpen
	m.sessionDetailY = state.SessionDetailY
	m.sessionContextOpen = state.SessionContextOpen
	m.sessionContextY = state.SessionContextY
	m.ops = state.Ops
	m.context = state.Context
	m.timer = state.Timer
	m.health = state.Health
	m.alertStatus = state.AlertStatus
	m.alertReminders = state.AlertReminders
	m.updateStatus = state.UpdateStatus
	m.updateChecking = state.UpdateChecking
	m.settings = state.Settings
	m.kernelInfo = state.KernelInfo
	m.elapsed = state.Elapsed
	m.timerTickSeq = state.TimerTickSeq
	m.pendingEvents = state.PendingEvents
	m.eventFlushScheduled = state.EventFlushScheduled
	m.errorNotice = state.ErrorNotice
	m.statusMsg = state.StatusMsg
	m.statusSeq = state.StatusSeq
	m.statusErr = state.StatusErr
	m.dialog = state.Dialog
	m.dialogErrorMessage = state.DialogErrorMessage
	m.dialogDeleteID = state.DialogDeleteID
	m.dialogRepoID = state.DialogRepoID
	m.dialogStreamID = state.DialogStreamID
	m.dialogIssueID = state.DialogIssueID
	m.dialogChoiceItems = state.DialogChoiceItems
	m.dialogChoiceValues = state.DialogChoiceValues
	m.dialogChoiceDetails = state.DialogChoiceDetails
	m.dialogChoiceGroups = state.DialogChoiceGroups
	m.dialogChoiceCurrent = state.DialogChoiceCurrent
	m.dialogChoiceCursor = state.DialogChoiceCursor
	m.dialogProcessing = state.DialogProcessing
	m.dialogProcessingLabel = state.DialogProcessingLabel
	m.dialogViewTitle = state.DialogViewTitle
	m.dialogViewName = state.DialogViewName
	m.dialogViewMeta = state.DialogViewMeta
	m.dialogViewBody = state.DialogViewBody
	m.dialogViewPath = state.DialogViewPath
	m.dialogSupportBundlePath = state.DialogSupportBundlePath
	if m.dialog == "" && m.timer != nil && m.timer.State == "expired" && !prevTimerExpired {
		m = m.openHardLimitExpiredDialog(m.terminalSessionTitle())
	}
	if m.dialog == "hard_limit_expired" ||
		m.dialog == "hard_limit_extend" ||
		m.dialog == "timer_countdown_extend" {
		m = m.withDialogState(m.hydrateHardLimitDialogStateFromTimer(m.dialogState()))
	}
	m.opsLimit = state.OpsLimit
	m.opsLimitPinned = state.OpsLimitPinned
	return m
}

func (m Model) dispatchMessageDeps() dispatchpkg.MessageDeps {
	return dispatchpkg.MessageDeps{
		DefaultOpsLimit: func(state dispatchpkg.MessageState) int {
			next := m.applyDispatchMessageState(state)
			return next.defaultOpsLimit()
		},
		CurrentOpsLimit: func(state dispatchpkg.MessageState) int {
			next := m.applyDispatchMessageState(state)
			return next.currentOpsLimit()
		},
		SaveTagFilters: func(filters map[string]string) tea.Cmd { return commands.SaveTagFilters(m.client, filters) },
		ClampFiltered: func(state *dispatchpkg.MessageState, pane Pane) {
			next := m.applyDispatchMessageState(*state)
			snapshot := next.selectionSnapshot()
			max := len(selectionpkg.FilteredIndices(snapshot, pane))
			if max == 0 {
				next.cursor[pane] = 0
			} else if next.cursor[pane] >= max {
				next.cursor[pane] = max - 1
			}
			*state = next.dispatchMessageState()
		},
		FilteredCursorForRawIndex: func(state *dispatchpkg.MessageState, pane Pane, rawIdx int) int {
			next := m.applyDispatchMessageState(*state)
			snapshot := next.selectionSnapshot()
			return selectionpkg.FilteredCursorForRawIndex(snapshot, pane, rawIdx)
		},
		SetStatus: func(state *dispatchpkg.MessageState, message string, isErr bool) tea.Cmd {
			next := m.applyDispatchMessageState(*state)
			cmd := next.setStatus(message, isErr)
			*state = next.dispatchMessageState()
			return cmd
		},
		OpenViewEntityDialog: func(state *dispatchpkg.MessageState, title, name, meta, body string) {
			next := m.applyDispatchMessageState(*state)
			next = next.openViewEntityDialog(title, name, meta, body)
			*state = next.dispatchMessageState()
		},
		OpenSupportBundleDialog: func(state *dispatchpkg.MessageState, path string, sizeBytes int64, windowLabel string) {
			next := m.applyDispatchMessageState(*state)
			next = next.openSupportBundleDialog(path, sizeBytes, windowLabel)
			*state = next.dispatchMessageState()
		},
		OpenOnboardingDialog: func(state *dispatchpkg.MessageState) {
			next := m.applyDispatchMessageState(*state)
			next = next.withDialogState(next.dialogSnapshot().OpenOnboarding())
			*state = next.dispatchMessageState()
		},
		CurrentDate: func(state dispatchpkg.MessageState) string {
			return m.applyDispatchMessageState(state).currentDate()
		},
		LoadReviewWindow: func(start, end string) tea.Cmd { return commands.LoadReviewWindow(m.client, start, end) },
		LoadMomentumRange: func(date string, windowDays int) tea.Cmd {
			return commands.LoadMomentumRange(m.client, date, windowDays)
		},
		LoadMomentumFocus: func(date string, windowDays int) tea.Cmd {
			return commands.LoadMomentumFocusWindow(m.client, date, windowDays)
		},
		LoadRepos:      func() tea.Cmd { return commands.LoadRepos(m.client) },
		LoadAllIssues:  func() tea.Cmd { return commands.LoadAllIssues(m.client) },
		LoadAllHabits:  func() tea.Cmd { return commands.LoadAllHabits(m.client) },
		LoadAllStreams: func() tea.Cmd { return commands.LoadAllStreams(m.client) },
		LoadStreams:    func(id int64) tea.Cmd { return commands.LoadStreams(m.client, id) },
		LoadIssues:     func(id int64) tea.Cmd { return commands.LoadIssues(m.client, id) },
		LoadHabits:     func(id int64) tea.Cmd { return commands.LoadHabits(m.client, id) },
		LoadHabitStreakDefinitions: func() tea.Cmd {
			return commands.LoadHabitStreakDefinitions(m.client)
		},
		LoadDueHabits:    func(date string) tea.Cmd { return commands.LoadDueHabits(m.client, date) },
		LoadTodayHabits:  func(date string) tea.Cmd { return commands.LoadTodayHabits(m.client, date) },
		LoadDailySummary: func(date string) tea.Cmd { return commands.LoadDailySummary(m.client, date) },
		LoadSummarySnapshot: func(date string) tea.Cmd {
			return commands.LoadSummarySnapshot(m.client, date)
		},
		LoadDailyStreaks:  func(date string) tea.Cmd { return commands.LoadDailyStreaks(m.client, date) },
		LoadWellbeing:     func(date string) tea.Cmd { return commands.LoadWellbeingDay(m.client, date) },
		LoadDailyPlan:     func(date string) tea.Cmd { return commands.LoadDailyPlan(m.client, date) },
		LoadExportAssets:  func() tea.Cmd { return commands.LoadExportAssets(m.client) },
		LoadExportReports: func() tea.Cmd { return commands.LoadExportReports(m.client) },
		LoadIssueSessions: func(id int64) tea.Cmd { return commands.LoadIssueSessions(m.client, id) },
		LoadHabitHistory: func(ctx *api.ActiveContext, selectedID *int64) tea.Cmd {
			return commands.LoadHabitHistory(m.client, ctx, selectedID)
		},
		LoadSessionHistoryFor200: func(state dispatchpkg.MessageState) tea.Cmd {
			next := m.applyDispatchMessageState(state)
			return commands.LoadSessionHistory(
				m.client,
				helperpkg.SessionHistoryScopeIssueID(next.timer),
				200,
			)
		},
		LoadSessionDetail:  func(id string) tea.Cmd { return commands.LoadSessionDetail(m.client, id) },
		LoadOps:            func(limit int) tea.Cmd { return commands.LoadOps(m.client, limit) },
		LoadContext:        func() tea.Cmd { return commands.LoadContext(m.client) },
		LoadTimer:          func() tea.Cmd { return commands.LoadTimer(m.client) },
		LoadHealth:         func() tea.Cmd { return commands.LoadHealth(m.client) },
		LoadAlertStatus:    func() tea.Cmd { return commands.LoadAlertStatus(m.client) },
		LoadAlertReminders: func() tea.Cmd { return commands.LoadAlertReminders(m.client) },
		LoadUpdateStatus:   func() tea.Cmd { return commands.LoadUpdateStatus(m.client) },
		LoadSettings:       func() tea.Cmd { return commands.LoadSettings(m.client) },
		LoadKernelInfo:     func() tea.Cmd { return commands.LoadKernelInfo(m.client) },
		NotifyAlert:        func(input sharedtypes.AlertRequest) tea.Cmd { return commands.NotifyAlert(m.client, input) },
		ReportHandledError: func(err error, operation string) tea.Cmd {
			if m.telemetry == nil {
				return nil
			}
			return func() tea.Msg {
				_ = m.telemetry.ReportError("handled", err, sharedposthog.Properties{
					"entrypoint": "tui",
					"operation":  operation,
				})
				return nil
			}
		},
		HealthTickAfter: commands.HealthTickAfter,
		TickAfter:       commands.TickAfter,
		WaitForEvent:    func() tea.Cmd { return commands.WaitForEvent(eventChannel) },
		HandleKernelEvent: func(state dispatchpkg.MessageState, event api.KernelEvent) (dispatchpkg.MessageState, tea.Cmd) {
			next := m.applyDispatchMessageState(state)
			nextModel, cmd := next.handleKernelEvent(event)
			return nextModel.dispatchMessageState(), cmd
		},
		HardLimitRemaining: func(timer *api.TimerState, elapsed int) int {
			return helperpkg.DerivedHardLimitRemainingSeconds(timer, elapsed, time.Now())
		},
		CloseEventStop: func() { m.stopEventStream() },
	}
}

func pluralIssues(n int) string {
	if n == 1 {
		return "1 issue"
	}
	return fmt.Sprintf("%d issues", n)
}

// monthBounds is the first and last day of date's month, or empty when date is not a date.
func monthBounds(date string) (string, string) {
	day, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", ""
	}
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	return first.Format("2006-01-02"), first.AddDate(0, 1, -1).Format("2006-01-02")
}
