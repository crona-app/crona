---
hosted: true
title: Screenshots and Walkthrough
description: A visual guide to Crona's terminal dashboards and workflows.
order: 6.5
---

Here is what a normal workday looks like in Crona: plan the day on Today, choose the next issue, run a focus session, then look back in Insights and Log.

These screenshots show the Crona 1.10.0 interface. They were captured with sample data.

## 1. Today: see the day

![Today view with the task list, habits due, calendar, and day summary](/screenshots/v1.10.0/today-dashboard.png)

Today brings the day's work together:
- **Tasks**: Issues planned, overdue, and upcoming for the selected date. Add an issue with `a`, start a quick timer with `A`, or bulk-add issues with `I`.
- **Habits**: Habits due on the selected date, with progress for each one.
- **Calendar**: The week or month around the selected date. Use `C` to switch between them.
- **Day summary**: Alignment, plan status, worked time, habit progress, and recent updates.
- **Navigation**: Use `,` and `.` to move between dates, and `g` to return to today.

## 2. Work: choose what to do next

![Work view with the scope tree, issue list, and selected issue details](/screenshots/v1.10.0/work-issues.png)

The Work tab has Issues, Habits, and Tags views, switched with `[` and `]`.

In Issues:
- **Scope tree**: Filter by stream, repository, or context, such as `Work > app`.
- **Issue list**: Open and done issues, with estimated and tracked time for each one.
- **Details**: Notes, sessions, status history, and tags for the selected issue.
- **Actions**: Press `f` to start a focus session on the selected issue, `s` to change its status, `d` to set a due date, and `m` to log work.

## 3. Focus: work in a timed session

![Active Pomodoro focus session showing the countdown, phase bar, cycle dots, and issue details](/screenshots/v1.10.0/focus-pomodoro.png)

Press `f` on an issue to open the session dialog, then choose a session type:
- **Stopwatch** runs open-ended.
- **Pomodoro** alternates focus and break phases. The countdown, phase bar, and cycle dots show where the timer stands.
- **Timer** counts down to a set duration.

Quick timers (`A` on Today or Work) start a session without choosing an issue first. When a session ends, attach the time to an existing issue, create a new one, or keep it as unplanned work.

## 4. Insights: look back without reconstructing the day

![Insights Review view with the day list, focus and wellbeing trends, and selected day details](/screenshots/v1.10.0/insights-review.png)

The Review view shows a range of days:
- **Trends**: Worked time, alignment, plan outcomes, and wellbeing in one place.
- **Day list**: Move through the range with `←` and `→`, and open a day in Today with `enter`.
- **Window**: Change the range with `+`, `-`, and `0`.
- **Work breakdown**: Group time by repository, stream, issue, tag, or segment.

![Insights Momentum view with the goal list, daily context chart, and selected period details](/screenshots/v1.10.0/insights-momentum.png)

The Momentum view tracks your goals. The goal list shows each goal's recent progress and whether it was met. The chart and details pane show progress for the selected goal, and `a`, `e`, and `x` create, edit, or disable a goal.

## 5. Log: review sessions, habits, and check-ins

![Log Check-ins view listing wellbeing check-ins by date with a detail pane](/screenshots/v1.10.0/log-checkins.png)

The Log tab has Sessions, Habits, and Check-ins views. The Check-ins view lists your daily mood, energy, sleep, and notes by date. Select an entry to see its details, edit it, or delete it after confirmation. Press `w` to record a new check-in.
