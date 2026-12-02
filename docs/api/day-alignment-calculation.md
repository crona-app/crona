---
title: Day Alignment calculation
description: Exact inputs, formulas, availability rules, and aggregation for Day Alignment.
hosted: true
badge: Beta
order: 7.5
---

# Day Alignment calculation

Day Alignment is a deterministic measure of whether recorded work matched the
user's existing daily plan and configured work window. It is not a measure of
work quality, focus, productivity, sufficient work volume, or break compliance.
It does not infer behavior from the daemon or require breaks to be recorded.

The current calculation is identified in API responses as
`algorithmVersion: "day_alignment_v2"`.

## The three displayed values

### Plan

Plan measures what fraction of recorded work time was attributed to an issue
listed on that logical day's retained daily plan:

```text
Plan % = 100 * clamp(planned work seconds, 0, total work seconds)
         / total work seconds
```

`clamp(x, 0, total)` means `min(max(x, 0), total)`. The percentage is only
calculated when total work seconds is greater than zero and a plan exists.

The plan is read from the daily commitment ledger for the same date. The
calculation compares each work record's `issue_id` with the retained plan
entries' `issue_id` values for that date. It does not infer the plan from the
issue's current status or current `todoForDate`. Entries remain relevant
to their original plan date if the issue was later completed, carried,
postponed, cleared, or otherwise updated. Changing the retained ledger can
change a historical Plan value.

An empty plan is treated the same as having no plan: Plan is unavailable (`null`)
because there was no recorded intention to compare against. When the plan has
at least one entry and work is assessable, Plan can be a measured `0%` if none
of the recorded work was linked to a planned issue.

### Rhythm

Rhythm measures what fraction of recorded work time fell between the configured
start and end boundaries:

```text
Rhythm % = 100 * clamp(inside-window work seconds, 0, total work seconds)
           / total work seconds
```

The same clamp applies. Rhythm is only calculated when total work seconds is
greater than zero, work data is complete, no seconds are unlocated, and a
valid work window exists.

Every second inside the window counts equally. There is no extra credit for
starting at the boundary, working continuously, filling the entire window, or
recording breaks. Work outside the window remains in the denominator.

Rhythm requires both Start of Day and End of Day to be enabled, with different
wall-clock times. If End of Day is earlier than Start of Day, the work window
ends on the following local date. If either boundary is disabled, or both
resolve to the same time, Rhythm is unavailable (`null`). If the window exists
and no work falls inside it, Rhythm is a measured `0%`.

### Alignment

Alignment is the equal-weight mean of Plan and Rhythm:

```text
Alignment = round((Plan % + Rhythm %) / 2)
```

The result is an integer from 0 through 100. The implementation uses Go's
`math.Round`, so a half point rounds up for these non-negative values. Both
components must be available to produce Alignment. If only one component is
available, the API returns that component with `status: "partial"` and keeps
`score` null.

For example, if 4 hours were recorded, 3 hours were on planned issues, and all
4 hours fell inside the work window:

```text
Plan      = 100 * 3 / 4 = 75%
Rhythm    = 100 * 4 / 4 = 100%
Alignment = round((75 + 100) / 2) = 88
```

## Inputs used

Only the following recorded data contributes to these calculations:

| Input | Fields or source | Used for |
| --- | --- | --- |
| Ended session | `sessions.user_id`, `issue_id`, `start_time`, `end_time`, `duration_seconds`, `deleted_at` (API fields include `issueId`, `startTime`, `endTime`, `durationSeconds`) | Select eligible work and associate it with an issue. Active sessions are not included. |
| Ended session segments | `session_segments.user_id`, `session_id`, `segment_type`, `start_time`, `end_time`, `elapsed_offset_seconds` | Work segments provide located intervals. Rest/break segments are ignored. |
| Daily plan | `daily_plans.date` and each retained `daily_plan_entries.issue_id` | Determine whether an interval contributes to planned work. Entry `status` does not determine whether it matches the plan. |
| Start of Day | `startOfDay`: enabled flag, default time, weekday overrides | Establish the logical-day start and, when enabled with End of Day, the work-window start. |
| End of Day | `endOfDay`: enabled flag, default time, weekday overrides | Establish the work-window end. |
| Away dates | `awayDates` and existing Away state for each logical date | Exclude Away dates from daily and range Alignment averages. |
| Daemon timezone and current time | Runtime location and clock | Resolve local boundaries, weekday overrides, logical today, and future dates. |

Estimates, issue completion state, issue priority, session count, mood, energy,
habits, task outcomes, timer gaps, and recorded break duration do not affect
Plan, Rhythm, or Alignment.

## Work-record selection and interval rules

The daemon reads only ended, non-deleted sessions owned by the current user
whose parent session interval overlaps the requested date range. It reads work
segments only; rest segments never count as work. If a session has segment
rows, their work segments are used and the whole-session duration is not added
again. A rest-only or otherwise non-work segmented session does not fall back
to its parent duration.

For a session with no segment rows, the daemon uses the parent session interval
as work. If `durationSeconds` exists and differs from the timestamp duration
by more than one second, the duration is retained as unlocated work rather
than assigned to a precise time of day. If it matches within one second, the
located interval's elapsed timestamp duration is used. A session with no
explicit duration also uses the elapsed time between its timestamps.

For a work segment, its interval is located from its start and end timestamps.
A non-zero `elapsedOffsetSeconds` makes that work quantity unlocated: the
adjusted seconds can be retained, but the segment cannot establish precise
time-of-day placement for Rhythm. Invalid timestamps, an end before a start,
segments outside their parent session, or an open segment on an ended session
cause a data error instead of a score.

### Overlapping work records

Located work intervals are unioned by wall-clock time. Any instant covered by
one or more work records contributes once to total work and Rhythm, not once
per record. This prevents duplicated or concurrent records from inflating the
denominator.

For Plan, each elementary interval is considered planned if **any** record
active during that interval is linked to an issue on that day's plan. For
example, if two records overlap and one is planned while the other is not, the
shared interval is counted once and classified as planned. An overlap by
itself does not make a day incomplete. The result includes the informational
reason `overlap_counted_once` so the UI can explain the deduplication.

The union is computed after clipping located records to each logical day's
reporting interval. Disjoint intervals remain additive; adjacent intervals
touching at a boundary do not double-count any time.

For each day, the implementation partitions located intervals at every start
and end instant (and at the work-window boundaries). For each resulting
non-overlapping piece, it:

1. Skips the piece if no work record covers it.
2. Adds its elapsed seconds once to total work.
3. Adds its seconds once to planned work if any covering record is linked to a
   planned issue.
4. Adds its seconds once to inside-window work if the piece falls within the
   work window.

Same-day unlocated seconds are then added to total work, and to planned work
when their issue is on the day's plan. They are not added to inside-window
work. Deduplication applies to located intervals. Because an unlocated record's
time placement is not trusted, an overlap involving unlocated work cannot be
reliably unioned; that quantity remains independently counted under the
unlocated-work rules and prevents Rhythm from being assessed. If the unlocated
record crosses logical dates, both components are withheld on each affected
date.

## Logical days and work windows

Date ranges are inclusive: each requested logical date gets a daily result.
The daemon uses the current Start of Day and End of Day settings and current
daemon timezone for all requested dates. Results therefore describe history
under current settings, not a saved snapshot of the settings that existed on
those historical dates. API rows identify this as
`boundaryBasis: "current_settings"` and include the timezone and resolved
timestamps.

When Start of Day is enabled, the logical reporting interval begins at that
date's configured start time and ends at the next date's configured start
time. Weekday overrides are applied to the date of each boundary. When Start
of Day is disabled, the logical reporting interval uses local civil midnight
to the next local midnight.

The work window begins at the logical reporting start. Its end is that date's
End of Day time; if that time is earlier than the start, the following date's
End of Day setting is used. The work window is clipped to the reporting
interval. Durations use actual elapsed time between instants, so a local day
around a daylight-saving transition can have a duration other than 24 hours.
Weekday override keys use ISO weekday numbers: Monday is `1` and Sunday is `7`.

Work before a configured logical-day start belongs to the preceding logical
date. For example, with a 09:00 Start of Day, work at 07:00 is assigned to
the previous logical date. The current logical date is marked provisional;
only ended sessions are included, and the value can change as more work is
recorded and sessions end.

## Incomplete and unavailable values

The API keeps missing evidence distinct from a measured zero:

| Situation | Result |
| --- | --- |
| No recorded work and complete work data | No score or components; `not_assessed` with `no_work`. |
| Work exists, but no daily plan entries exist | Plan and combined Alignment are null; Rhythm can still be available. |
| Work exists, but a valid start/end window does not exist | Rhythm and combined Alignment are null; Plan can still be available. |
| Work exists, a plan exists, and no work maps to planned issues | Plan is measured as `0%`. |
| Work exists, a valid window exists, and no work is inside it | Rhythm is measured as `0%`. |
| A day is marked Away | `away`; excluded from score/component averages even if work records exist. |
| A requested date is after the current logical date | `future`; excluded from averages. |
| A same-day unlocated quantity is known | It can contribute to total and Plan, but Rhythm is unavailable because its exact timing is unknown. |
| An unlocated session crosses logical-day boundaries | Both components are withheld on affected days; unknown seconds are not arbitrarily split across dates. |

Daily `status` is one of `assessed`, `partial`, `not_assessed`, `away`, or
`future`. `score`, `planPercent`, and `rhythmPercent` are nullable. A null is
not equivalent to `0`.

The daily response also exposes `workedSeconds`, `plannedWorkedSeconds`,
`insideWindowSeconds`, and `unlocatedWorkSeconds` so the inputs to the
percentages can be inspected. It includes `workDataComplete`, `provisional`,
`boundaryBasis`, `timezone`, and the resolved reporting/work-window timestamps.
The summary response exposes the combined and component percentages, their
assessed-day counts, Away/unassessed/future counts, and whether any included
day is provisional.

Reason values can include `no_work`, `no_plan`, `missing_boundaries`,
`unlocated_work`, and `overlap_counted_once`; Away and future rows use `away` and
`future`. `overlap_counted_once` is informational and does not make the day
incomplete.

## Range summaries

Range summaries average daily values, not pooled seconds. A long workday does
not outweigh a short workday:

```text
Range Plan %  = mean of daily Plan % values that are available
Range Rhythm % = mean of daily Rhythm % values that are available
Range Alignment = round(mean of each fully assessed day's unrounded
                        (Plan % + Rhythm %) / 2)
```

The daemon retains unrounded component values through aggregation and rounds
only the final combined integer score. It does not average already rounded
daily Alignment integers. Away and future dates are omitted. Plan and Rhythm
means use their own available-day sets; the combined Alignment mean uses only
days with both components. The response reports `assessedDays`,
`planAssessedDays`, `rhythmAssessedDays`, `awayDays`, `unassessedDays`, and
`futureDays` so the available sample is explicit. `unassessedDays` counts both
partial and not-assessed dates; it excludes Away and Future dates.

If at least one fully assessed day remains, the range has an assessed score.
If there are component averages but no fully assessed days, the range is
`partial` with a null combined score. If there are no available values and
every requested date is Away or Future, the range is `away` when any of those
dates is Away; otherwise, it is `future`. Other ranges with no available
values are `not_assessed`.

## Displayed gauges

Plan and Rhythm are shown in separate gauges alongside the combined Alignment
gauge. The component values are floating-point percentages in the API; the TUI
formats them to the nearest whole percent. Gauge colors are presentation only:
values below 45 are red, values from 45 up to (but not including) 75 are
yellow, and values of 75 or more are green. A missing component is shown as a
dash in the dim color. These colors do not change the calculation.

## API and implementation reference

Protocol `2.0` exposes:

- `dashboard.day_alignment` for a whole-day summary range. Repo, stream, issue,
  tag, and grouping filters are rejected.
- `dashboard.day_alignment_range` for one explicit row per requested date.

The current TUI calls these methods directly. Legacy Focus Score methods remain
separate and are not substituted for Day Alignment.

Implementation source of truth:

- `kernel/internal/store/repositories/alignment_work.go` — work-record loading
  and location confidence.
- `kernel/internal/core/commands/day_alignment_window.go` — logical-day and
  work-window construction.
- `kernel/internal/core/commands/day_alignment_work.go` — date splitting,
  interval union, and overlap classification.
- `kernel/internal/core/commands/day_alignment_math.go` — component
  availability, formulas, and range aggregation.
- `kernel/internal/core/commands/day_alignment.go` — settings, plans, Away,
  and read-only range orchestration.
- `shared/types/day_alignment.go` — response fields and statuses.
