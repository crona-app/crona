package commands

import (
	viewtypes "crona.work/tui/internal/tui/views/types"
	"time"

	sharedtypes "crona.work/shared/types"
	"crona.work/tui/internal/api"
	"crona.work/tui/internal/logger"

	tea "github.com/charmbracelet/bubbletea"
)

func LoadRepos(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		repos, err := c.ListRepos()
		if err != nil {
			logger.Errorf("loadRepos: %v", err)
			return ErrMsg{Err: err}
		}
		return ReposLoadedMsg{Repos: repos}
	}
}

func LoadStreams(c *api.Client, repoID int64) tea.Cmd {
	return func() tea.Msg {
		streams, err := c.ListStreams(repoID)
		if err != nil {
			logger.Errorf("loadStreams(%d): %v", repoID, err)
			return ErrMsg{Err: err}
		}
		return StreamsLoadedMsg{Streams: streams}
	}
}

// LoadAllStreams lists every repo's streams.
func LoadAllStreams(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		repos, err := c.ListRepos()
		if err != nil {
			logger.Errorf("loadAllStreams: %v", err)
			return ErrMsg{Err: err}
		}
		streams := []api.Stream{}
		for _, repo := range repos {
			repoStreams, err := c.ListStreams(repo.ID)
			if err != nil {
				logger.Errorf("loadAllStreams(%d): %v", repo.ID, err)
				return ErrMsg{Err: err}
			}
			streams = append(streams, repoStreams...)
		}
		return AllStreamsLoadedMsg{Streams: streams}
	}
}

func LoadAllHabits(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		habits, err := c.ListAllHabits()
		if err != nil {
			logger.Errorf("loadAllHabits: %v", err)
			return ErrMsg{Err: err}
		}
		return AllHabitsLoadedMsg{Habits: habits}
	}
}

func LoadTags(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		tags, err := c.ListTags()
		if err != nil {
			logger.Errorf("loadTags: %v", err)
			return ErrMsg{Err: err}
		}
		return TagsLoadedMsg{Tags: tags}
	}
}

func LoadHabitStreakDefinitions(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		defs, err := c.ListHabitStreakDefinitions()
		if err != nil {
			logger.Errorf("loadHabitStreakDefinitions: %v", err)
			return ErrMsg{Err: err}
		}
		return HabitStreakDefinitionsLoadedMsg{Definitions: defs}
	}
}

func LoadMomentumRange(c *api.Client, endDate string, windowDays int) tea.Cmd {
	return func() tea.Msg {
		cards, err := c.GetMomentumRange(endDate, windowDays)
		if err != nil {
			logger.Errorf("loadMomentumRange(%s,%d): %v", endDate, windowDays, err)
			return ErrMsg{Err: err}
		}
		return MomentumRangeLoadedMsg{Cards: cards}
	}
}

// MomentumBucketLoadedMsg is a bucket's contributors for the Momentum pane; Detail is nil
// when loading failed.
type MomentumBucketLoadedMsg struct {
	Key    string
	Detail *api.MomentumDetail
}

// LoadMomentumBucket loads the bucket holding date for the contributors pane.
func LoadMomentumBucket(c *api.Client, key, id, date string, windowDays int) tea.Cmd {
	return func() tea.Msg {
		detail, err := c.GetMomentumDetail(id, date, windowDays)
		if err != nil {
			logger.Errorf("loadMomentumBucket(%s,%s,%d): %v", id, date, windowDays, err)
		}
		return MomentumBucketLoadedMsg{Key: key, Detail: detail}
	}
}

func LoadMomentumFocusWindow(c *api.Client, date string, windowDays int) tea.Cmd {
	if windowDays < 1 {
		windowDays = 30
	}
	if windowDays > 30 {
		windowDays = 30
	}
	start := shiftISODate(date, -(windowDays - 1))
	return tea.Batch(
		func() tea.Msg {
			days, err := c.GetMetricsRange(start, date)
			if err != nil {
				logger.Errorf("loadMomentumFocusRange: %v", err)
				return ErrMsg{Err: err}
			}
			return MomentumMetricsRangeLoadedMsg{Days: days}
		},
		func() tea.Msg {
			rollup, err := c.GetMetricsRollup(start, date)
			if err != nil {
				logger.Errorf("loadMomentumFocusRollup: %v", err)
				return ErrMsg{Err: err}
			}
			return MomentumMetricsRollupLoadedMsg{Rollup: rollup}
		},
	)
}

func LoadIssues(c *api.Client, streamID int64) tea.Cmd {
	return func() tea.Msg {
		issues, err := c.ListIssues(streamID)
		if err != nil {
			logger.Errorf("loadIssues(%d): %v", streamID, err)
			return ErrMsg{Err: err}
		}
		return IssuesLoadedMsg{StreamID: streamID, Issues: issues}
	}
}

func LoadIssuesSelecting(c *api.Client, streamID, selectedIssueID int64) tea.Cmd {
	return func() tea.Msg {
		issues, err := c.ListIssues(streamID)
		if err != nil {
			logger.Errorf("loadIssues(%d): %v", streamID, err)
			return ErrMsg{Err: err}
		}
		return IssuesLoadedMsg{
			StreamID:        streamID,
			Issues:          issues,
			SelectedIssueID: new(selectedIssueID),
		}
	}
}

func LoadHabits(c *api.Client, streamID int64) tea.Cmd {
	return func() tea.Msg {
		habits, err := c.ListHabits(streamID)
		if err != nil {
			logger.Errorf("loadHabits(%d): %v", streamID, err)
			return ErrMsg{Err: err}
		}
		return HabitsLoadedMsg{StreamID: streamID, Habits: habits}
	}
}

func LoadHabitHistory(
	c *api.Client,
	context *api.ActiveContext,
	selectedHabitHistoryID *int64,
) tea.Cmd {
	return func() tea.Msg {
		var repoID, streamID *int64
		if context != nil {
			repoID = context.RepoID
			streamID = context.StreamID
		}
		completions, err := c.ListHabitHistory(repoID, streamID)
		if err != nil {
			logger.Errorf("loadHabitHistory: %v", err)
			return ErrMsg{Err: err}
		}
		return HabitHistoryLoadedMsg{
			Completions:            completions,
			SelectedHabitHistoryID: selectedHabitHistoryID,
			Scope:                  context,
		}
	}
}

func LoadAllIssues(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		issues, err := c.ListAllIssues()
		if err != nil {
			logger.Errorf("loadAllIssues: %v", err)
			return ErrMsg{Err: err}
		}
		return AllIssuesLoadedMsg{Issues: issues}
	}
}

func LoadAllIssuesSelecting(c *api.Client, selectedIssueID int64) tea.Cmd {
	return func() tea.Msg {
		issues, err := c.ListAllIssues()
		if err != nil {
			logger.Errorf("loadAllIssues: %v", err)
			return ErrMsg{Err: err}
		}
		return AllIssuesLoadedMsg{Issues: issues, SelectedIssueID: new(selectedIssueID)}
	}
}

func LoadDueHabits(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		habits, err := c.ListDueHabits(date)
		if err != nil {
			logger.Errorf("loadDueHabits: %v", err)
			return ErrMsg{Err: err}
		}
		return DueHabitsLoadedMsg{Habits: habits}
	}
}

// LoadTodayHabits loads today's habit status without changing Daily's selected date.
func LoadTodayHabits(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		habits, err := c.ListDueHabits(date)
		if err != nil {
			return ErrMsg{Err: err}
		}
		return TodayHabitsLoadedMsg{Date: date, Habits: habits}
	}
}

func LoadDailySummary(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		summary, err := c.GetDailySummary(date)
		if err != nil {
			logger.Errorf("loadDailySummary: %v", err)
			return ErrMsg{Err: err}
		}
		return DailySummaryLoadedMsg{Summary: summary}
	}
}

func LoadSummarySnapshot(c *api.Client, date string) tea.Cmd {
	gen := c.AlignmentGeneration()
	return func() tea.Msg {
		summary, err := c.GetDailySummary(date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary issues"}
		}
		habits, err := c.ListDueHabits(date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary habits"}
		}
		plan, err := c.GetDailyPlan(date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary plan"}
		}
		checkIn, err := c.GetDailyCheckIn(date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary check-in"}
		}
		lastCheckIn, lastCheckInAt := "", ""
		if checkIn != nil && checkIn.Date <= date {
			lastCheckIn, lastCheckInAt = checkIn.Date, checkIn.CreatedAt
		}
		if recent, err := c.ListDailyCheckIns(shiftISODate(date, -365), date); err == nil {
			for _, item := range recent {
				if item.Date <= date &&
					(item.Date > lastCheckIn || (item.Date == lastCheckIn && lastCheckInAt == "")) {
					lastCheckIn, lastCheckInAt = item.Date, item.CreatedAt
				}
			}
		}
		rollup, err := c.GetMetricsRollup(shiftISODate(date, -6), date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary rollup"}
		}
		streaks, err := c.GetMetricsLifetimeStreaks(date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary streaks"}
		}
		alignment, alignmentErr := c.GetDayAlignmentSummary(date, date)
		alignmentError := ""
		if alignmentErr != nil {
			alignmentError = alignmentErr.Error()
			alignment = &api.DayAlignmentSummary{
				StartDate: date,
				EndDate:   date,
				Status:    sharedtypes.DayAlignmentNotAssessed,
			}
		}
		metricsDays, err := c.GetMetricsRange(date, date)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary metrics"}
		}
		var metrics *api.DailyMetricsDay
		if len(metricsDays) > 0 {
			metrics = &metricsDays[0]
		}
		monthStart := date[:7] + "-01"
		monthEnd := shiftISODate(monthStart, 40)
		monthEnd = monthEnd[:7] + "-01"
		monthEnd = shiftISODate(monthEnd, -1)
		alignments, calendarErr := c.GetDayAlignmentRange(monthStart, monthEnd)
		calendarError := ""
		if calendarErr != nil {
			calendarError = calendarErr.Error()
		}
		calendarAlignment := map[string]api.DayAlignmentDay{}
		for _, day := range alignments {
			calendarAlignment[day.Date] = day
		}
		calendarMetrics, err := c.GetMetricsRange(monthStart, monthEnd)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary calendar working time"}
		}
		calendarWork := make(map[string]int, len(calendarMetrics))
		for _, day := range calendarMetrics {
			calendarWork[day.Date] = day.WorkedSeconds
		}

		updates, titles, updatesErr := loadSummaryUpdates(c, date)
		if updatesErr != nil {
			logger.Errorf("load summary updates: %v", updatesErr)
		}
		return SummarySnapshotLoadedMsg{Snapshot: &api.SummarySnapshot{
			Date:          date,
			Issues:        summary,
			Habits:        habits,
			Plan:          plan,
			CheckIn:       checkIn,
			LastCheckIn:   lastCheckIn,
			LastCheckInAt: lastCheckInAt,
			Rollup:        rollup,
			Streaks:       streaks,
			Alignment:     alignment, AlignmentError: alignmentError, AlignmentGeneration: gen, CalendarAlignment: calendarAlignment, CalendarAlignmentError: calendarError,
			Metrics: metrics,

			CalendarWork:             calendarWork,
			RecentUpdates:            updates,
			UpdateTitles:             titles,
			RecentUpdatesUnavailable: updatesErr != nil,
		}}
	}
}

func LoadSummaryCalendarScores(c *api.Client, start, end string) tea.Cmd {
	gen := c.AlignmentGeneration()
	return func() tea.Msg {
		alignments, alignmentErr := c.GetDayAlignmentRange(start, end)
		metrics, err := c.GetMetricsRange(start, end)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load summary calendar working time"}
		}
		return SummaryCalendarScoresLoadedMsg{
			Start:     start,
			End:       end,
			Alignment: alignments, AlignmentErr: alignmentErr, Generation: gen,
			Metrics: metrics,
		}
	}
}

func LoadDailyPlan(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		plan, err := c.GetDailyPlan(date)
		if err != nil {
			logger.Errorf("loadDailyPlan: %v", err)
			return ErrMsg{Err: err}
		}
		return DailyPlanLoadedMsg{Plan: plan}
	}
}

func LoadDailyCheckIn(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		requestedAt := time.Now()
		checkIn, err := c.GetDailyCheckIn(date)
		if err != nil {
			logger.Errorf("loadDailyCheckIn: %v", err)
			return ErrMsg{Err: err}
		}
		return DailyCheckInLoadedMsg{Date: date, CheckIn: checkIn, RequestedAt: requestedAt}
	}
}

func LoadMetricsRange(c *api.Client, start, end string) tea.Cmd {
	return func() tea.Msg {
		days, err := c.GetMetricsRange(start, end)
		if err != nil {
			logger.Errorf("loadMetricsRange: %v", err)
			return ErrMsg{Err: err}
		}
		return MetricsRangeLoadedMsg{Days: days}
	}
}

func LoadMetricsRollup(c *api.Client, start, end string) tea.Cmd {
	return func() tea.Msg {
		rollup, err := c.GetMetricsRollup(start, end)
		if err != nil {
			logger.Errorf("loadMetricsRollup: %v", err)
			return ErrMsg{Err: err}
		}
		return MetricsRollupLoadedMsg{Rollup: rollup}
	}
}

func LoadMetricsStreaks(c *api.Client, start, end string) tea.Cmd {
	return func() tea.Msg {
		streaks, err := c.GetMetricsStreaks(start, end)
		if err != nil {
			logger.Errorf("loadMetricsStreaks: %v", err)
			return ErrMsg{Err: err}
		}
		return StreaksLoadedMsg{Streaks: streaks}
	}
}

func LoadMetricsLifetimeStreaks(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		streaks, err := c.GetMetricsLifetimeStreaks(date)
		if err != nil {
			logger.Errorf("loadMetricsLifetimeStreaks: %v", err)
			return ErrMsg{Err: err}
		}
		return StreaksLoadedMsg{Streaks: streaks}
	}
}

// LoadDetailHabitHistory loads one habit's history across every repo and stream.
func LoadDetailHabitHistory(c *api.Client, habitID int64, generation uint64) tea.Cmd {
	return func() tea.Msg {
		completions, err := c.ListHabitHistory(nil, nil)
		if err != nil {
			logger.Errorf("loadDetailHabitHistory(%d): %v", habitID, err)
			return ErrMsg{Err: err}
		}
		own := []api.HabitCompletion{}
		for _, completion := range completions {
			if completion.HabitID == habitID {
				own = append(own, completion)
			}
		}
		return DetailHabitHistoryLoadedMsg{
			HabitID:     habitID,
			Completions: own,
			Generation:  generation,
		}
	}
}

func LoadIssueSessions(c *api.Client, issueID int64) tea.Cmd {
	return func() tea.Msg {
		sessions, err := c.ListSessionsByIssue(issueID)
		if err != nil {
			logger.Errorf("loadIssueSessions(%d): %v", issueID, err)
			return ErrMsg{Err: err}
		}
		return IssueSessionsLoadedMsg{IssueID: issueID, Sessions: sessions}
	}
}

// LoadDetailIssueHistory loads an issue's sessions with their parsed notes for Daily's
// detail pane.
func LoadDetailIssueHistory(c *api.Client, issueID int64, generation uint64) tea.Cmd {
	return func() tea.Msg {
		sessions, err := c.ListSessionHistory(&issueID, 0)
		if err != nil {
			logger.Errorf("loadDetailIssueHistory(%d): %v", issueID, err)
			return ErrMsg{Err: err}
		}
		return DetailIssueHistoryLoadedMsg{
			IssueID:    issueID,
			Sessions:   sessions,
			Generation: generation,
		}
	}
}

func LoadSessionHistory(c *api.Client, issueID *int64, limit int) tea.Cmd {
	return func() tea.Msg {
		sessions, err := c.ListSessionHistory(issueID, limit)
		if err != nil {
			logger.Errorf("loadSessionHistory: %v", err)
			return ErrMsg{Err: err}
		}
		return SessionHistoryLoadedMsg{Sessions: sessions}
	}
}

func LoadSessionDetail(c *api.Client, id string) tea.Cmd {
	return func() tea.Msg {
		detail, err := c.GetSessionDetail(id)
		if err != nil {
			logger.Errorf("loadSessionDetail(%s): %v", id, err)
			return SessionDetailFailedMsg{Err: err}
		}
		return SessionDetailLoadedMsg{Detail: detail}
	}
}

func LoadOps(c *api.Client, limit int) tea.Cmd {
	return func() tea.Msg {
		ops, err := c.ListOps(limit)
		if err != nil {
			logger.Errorf("loadOps: %v", err)
			return ErrMsg{Err: err}
		}
		return OpsLoadedMsg{Ops: ops}
	}
}

func LoadContext(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, err := c.GetContext()
		if err != nil {
			logger.Errorf("loadContext: %v", err)
			return ErrMsg{Err: err}
		}
		return ContextLoadedMsg{Ctx: ctx}
	}
}

func LoadTimer(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		t, err := c.GetTimerState()
		if err != nil {
			logger.Errorf("loadTimer: %v", err)
			return ErrMsg{Err: err}
		}
		return TimerLoadedMsg{Timer: t}
	}
}

func LoadHealth(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		h, err := c.GetHealth()
		if err != nil {
			logger.Errorf("loadHealth: %v", err)
			return ErrMsg{Err: err}
		}
		return HealthLoadedMsg{Health: h}
	}
}

func LoadUpdateStatus(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		status, err := c.GetUpdateStatus()
		if err != nil {
			logger.Errorf("loadUpdateStatus: %v", err)
			return ErrMsg{Err: err}
		}
		return UpdateStatusLoadedMsg{Status: status}
	}
}

func LoadSettings(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		settings, err := c.GetSettings()
		if err != nil {
			logger.Errorf("loadSettings: %v", err)
			return ErrMsg{Err: err}
		}
		return SettingsLoadedMsg{Settings: settings}
	}
}

func LoadKernelInfo(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		info, err := c.GetKernelInfo()
		if err != nil {
			logger.Errorf("loadKernelInfo: %v", err)
			return ErrMsg{Err: err}
		}
		return KernelInfoLoadedMsg{Info: info}
	}
}

func LoadExportAssets(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		assets, err := c.GetExportAssets()
		if err != nil {
			logger.Errorf("loadExportAssets: %v", err)
			return ErrMsg{Err: err}
		}
		return ExportAssetsLoadedMsg{Assets: assets}
	}
}

func LoadExportReports(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		reports, err := c.ListExportReports()
		if err != nil {
			logger.Errorf("loadExportReports: %v", err)
			return ErrMsg{Err: err}
		}
		return ExportReportsLoadedMsg{Reports: reports}
	}
}

func TickAfter(seq int) tea.Cmd {
	delay := time.Until(time.Now().Truncate(time.Second).Add(time.Second))
	if delay <= 0 {
		delay = time.Second
	}
	return tea.Tick(delay, func(_ time.Time) tea.Msg {
		return TimerTickMsg{Seq: seq}
	})
}

func HealthTickAfter() tea.Cmd {
	return tea.Tick(5*time.Second, func(_ time.Time) tea.Msg {
		return HealthTickMsg{}
	})
}

func ClearStatusAfter(seq int, d time.Duration) tea.Cmd {
	return tea.Tick(d, func(_ time.Time) tea.Msg {
		return ClearStatusMsg{Seq: seq}
	})
}

func WaitForEvent(ch <-chan api.KernelEvent) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-ch
		if !ok {
			return nil
		}
		return KernelEventMsg{Event: event}
	}
}

// LoadWellbeing reloads the date's wellbeing and then Review's window around it.
func LoadWellbeing(c *api.Client, date string) tea.Cmd {
	return tea.Batch(LoadWellbeingDay(c, date), RequestRollupRefresh())
}

func LoadDailyStreaks(c *api.Client, date string) tea.Cmd {
	return func() tea.Msg {
		streaks, err := c.GetMetricsLifetimeStreaks(date)
		if err != nil {
			logger.Errorf("loadDailyStreaks: %v", err)
			return ErrMsg{Err: err}
		}
		return DailyStreaksLoadedMsg{Streaks: streaks}
	}
}

// LoadWellbeingDay loads the date's plan, check-in and lifetime streaks.
func LoadWellbeingDay(c *api.Client, date string) tea.Cmd {
	return tea.Batch(
		LoadDailyPlan(c, date),
		LoadDailyCheckIn(c, date),
		LoadMetricsLifetimeStreaks(c, date),
	)
}

// LoadReviewWindow loads everything Review shows over start..end.
func LoadReviewWindow(c *api.Client, start, end string) tea.Cmd {
	return tea.Batch(
		LoadReviewCompare(c, start, end),
		LoadRollupSummaries(c, start, end),
		LoadMetricsRange(c, start, end),
		LoadMetricsRollup(c, start, end),
	)
}

// RequestRollupRefresh asks the model to reload Review's window, which only it knows.
func RequestRollupRefresh() tea.Cmd {
	return func() tea.Msg { return RollupRefreshRequestedMsg{} }
}

func LoadRollupSummaries(c *api.Client, start, end string) tea.Cmd {
	return tea.Batch(
		LoadDashboardWindow(c, start, end),
		LoadFocusScore(c, start, end, 7),
		LoadRollupFocusWindow(c, start, end),
		LoadGoalProgress(c, start, end),
	)
}

func LoadRollupFocusWindow(c *api.Client, start, end string) tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			days, err := c.GetMetricsRange(start, end)
			if err != nil {
				logger.Errorf("loadRollupFocusRange: %v", err)
				return ErrMsg{Err: err}
			}
			return RollupMetricsRangeLoadedMsg{Days: days}
		},
		func() tea.Msg {
			rollup, err := c.GetMetricsRollup(start, end)
			if err != nil {
				logger.Errorf("loadRollupFocusRollup: %v", err)
				return ErrMsg{Err: err}
			}
			return RollupMetricsRollupLoadedMsg{Rollup: rollup}
		},
	)
}

func LoadDashboardWindow(c *api.Client, start, end string) tea.Cmd {
	return func() tea.Msg {
		repoID, streamID, issueID, err := currentContextScope(c)
		if err != nil {
			logger.Errorf("loadDashboardWindow: %v", err)
			return ErrMsg{Err: err}
		}
		summary, err := c.GetDashboardWindowSummary(start, end, repoID, streamID, issueID)
		if err != nil {
			logger.Errorf("loadDashboardWindow: %v", err)
			return ErrMsg{Err: err}
		}
		return DashboardWindowLoadedMsg{Summary: summary}
	}
}

func LoadFocusScore(c *api.Client, start, end string, windowDays int) tea.Cmd {
	return LoadDayAlignment(c, start, end, windowDays)
}

func LoadGoalProgress(c *api.Client, start, end string) tea.Cmd {
	return func() tea.Msg {
		repoID, streamID, issueID, err := currentContextScope(c)
		if err != nil {
			logger.Errorf("loadGoalProgress: %v", err)
			return ErrMsg{Err: err}
		}
		groupBy := goalProgressGroupForScope(repoID, streamID, issueID)
		summary, err := c.GetGoalProgressSummary(start, end, groupBy, repoID, streamID, issueID)
		if err != nil {
			logger.Errorf("loadGoalProgress: %v", err)
			return ErrMsg{Err: err}
		}
		return GoalProgressLoadedMsg{Summary: summary}
	}
}

func shiftISODate(date string, days int) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

func currentContextScope(c *api.Client) (*int64, *int64, *int64, error) {
	ctx, err := c.GetContext()
	if err != nil {
		return nil, nil, nil, err
	}
	if ctx == nil {
		return nil, nil, nil, nil
	}
	return ctx.RepoID, ctx.StreamID, ctx.IssueID, nil
}

func goalProgressGroupForScope(repoID, streamID, issueID *int64) string {
	switch {
	case issueID != nil:
		return string(sharedtypes.GoalProgressGroupIssue)
	case streamID != nil:
		return string(sharedtypes.GoalProgressGroupStream)
	default:
		return string(sharedtypes.GoalProgressGroupRepo)
	}
}

func LoadSessionPreview(c *api.Client, id string) tea.Cmd {
	return func() tea.Msg {
		detail, err := c.GetSessionDetail(id)
		if err != nil {
			logger.Errorf("loadSessionPreview(%s): %v", id, err)
			return SessionPreviewFailedMsg{ID: id, Err: err}
		}
		return SessionPreviewLoadedMsg{Detail: detail}
	}
}

// WorkBreakdownLoadedMsg is the Day summary's work breakdown for the query named by Key.
type WorkBreakdownLoadedMsg struct {
	Key     string
	Summary *api.TimeDistributionSummary
}

func LoadWorkBreakdown(
	c *api.Client,
	key, start, end, group string,
	repoID, streamID *int64,
	tag string,
) tea.Cmd {
	return func() tea.Msg {
		summary, err := c.GetWorkBreakdown(start, end, group, repoID, streamID, tag)
		if err != nil {
			return ErrMsg{Err: err, Operation: "load work breakdown"}
		}
		return WorkBreakdownLoadedMsg{Key: key, Summary: summary}
	}
}

// ReviewCompareLoadedMsg is the window's daily focus scores and the previous window's
// totals, for Review's matrix.
type ReviewCompareLoadedMsg struct {
	Start, End string
	Scores     []api.FocusScoreRangeDay
	Alignment  []api.DayAlignmentDay
	Generation uint64
	Prev       viewtypes.ReviewPrev
}

// LoadReviewCompare loads the window's daily focus scores and the same-length window
// before it. A failed comparison leaves the column blank rather than failing the view.
func LoadReviewCompare(c *api.Client, start, end string) tea.Cmd {
	gen := c.AlignmentGeneration()
	return func() tea.Msg {
		msg := ReviewCompareLoadedMsg{Start: start, End: end, Generation: gen}
		msg.Alignment, _ = c.GetDayAlignmentRange(start, end)
		first, err1 := time.Parse("2006-01-02", start)
		last, err2 := time.Parse("2006-01-02", end)
		if err1 != nil || err2 != nil {
			return msg
		}
		days := int(last.Sub(first).Hours()/24) + 1
		prevEnd := first.AddDate(0, 0, -1).Format("2006-01-02")
		prevStart := first.AddDate(0, 0, -days).Format("2006-01-02")
		msg.Prev.Rollup, _ = c.GetMetricsRollup(prevStart, prevEnd)
		msg.Prev.Window, _ = c.GetDashboardWindowSummary(prevStart, prevEnd, nil, nil, nil)
		msg.Prev.Alignment, _ = c.GetDayAlignmentSummary(prevStart, prevEnd)
		return msg
	}
}
