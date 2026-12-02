---
title: Focus and Wellbeing
description: Sessions, timers, context, check-ins, momentum, dashboards, and metrics.
hosted: true
badge: Beta
order: 7.4
---

# Focus and Wellbeing

:::note[Protocol compatibility]
The focus-score dashboard methods and logical-date synchronization require protocol `1.5`. Read `kernel.info.get` before using `dashboard.focus_score`, `dashboard.focus_score_range`, or relying on configured Start of Day semantics across clients.
:::

## Sessions and timers

Sessions: `session.list_by_issue`, `session.get`, `session.detail`, `session.get_active`, `session.start`, `session.pause`, `session.resume`, `session.end`, `session.log_manual`, `session.amend_note`, and `session.history`.

Timers: `timer.get_state`, `timer.start`, `timer.activity.touch`, `timer.pause`, `timer.resume`, `timer.advance`, `timer.extend`, `timer.defer_break`, and `timer.end`.

Ad hoc timers require protocol `1.6` or newer. Check `kernel.info.get` before sending `adhoc: true` to `timer.start`; older daemons may ignore that field and use the active issue context. Ad hoc starts preserve the active context. Timer state exposes `adhoc`, and `timer.end` accepts `adhocResolution` (`attach`, `create`, or `keep`) with the destination fields in `EndSessionRequest`.

Timer mutations may emit session and timer events. Treat the daemon response as the immediate source of truth, then apply later events in order.

## Context

| Method | Purpose |
| --- | --- |
| `context.get` | Read active repository, stream, and issue context. |
| `context.set` | Set a complete context. |
| `context.switch_repo` / `context.switch_stream` / `context.switch_issue` | Change one context dimension. |
| `context.clear_issue` / `context.clear` | Clear issue context or all context. |

## Check-ins and momentum

Check-ins use `checkin.get`, `checkin.upsert`, `checkin.delete`, and `checkin.range`. Momentum uses `momentum.list`, `momentum.create`, `momentum.update`, `momentum.delete`, `momentum.range`, and `momentum.detail`.

## Metrics and dashboards

Use `metrics.range`, `metrics.rollup`, `metrics.streaks`, and `metrics.streaks_lifetime` for metric data. Dashboard views are provided by `dashboard.window`, `dashboard.focus_score`, `dashboard.focus_score_range`, `dashboard.distribution`, and `dashboard.goal_progress`.

Date ranges should use the logical date defined by Crona’s configured start-of-day boundary. Do not independently roll a view over at local calendar midnight.

## Day Alignment (protocol 2.0)

Day Alignment measures whether recorded attention followed the existing daily plan and stayed within the configured working window. It does not measure output quality, concentration, sufficient work volume or break compliance.

- `dashboard.day_alignment` accepts a whole-day `DashboardSummaryQuery` date range. Repo, stream, issue, tag and grouping filters are rejected.
- `dashboard.day_alignment_range` accepts `DateRangeQuery` and returns an explicit row for every requested logical date.
- Plan alignment is planned-issue work seconds divided by all recorded work seconds. Membership comes from the retained daily commitment ledger, including commitments subsequently completed, carried or cleared. Later edits can reclassify that day's recorded work.
- Rhythm alignment is work seconds inside the configured start/end window divided by recorded work seconds. All times inside the window count equally; filling the window or starting exactly on time earns no extra credit.
- The combined score is the rounded equal-weight mean of the two percentages, only when both are known. Four hours recorded, three on planned issues, all within the window gives Plan 75%, Rhythm 100%, Alignment 88.
- Range summaries average eligible daily values equally, retaining unrounded values until the final score. They report separate assessed-day counts for combined, plan and rhythm values.

`score`, `planPercent` and `rhythmPercent` are nullable. Zero is a measured result; null is missing evidence. Status is `assessed`, `partial`, `not_assessed`, `away` or `future`, with reason codes. No work is not assessed. Work without a plan can have rhythm information but no combined score. Disabled or equal start/end boundaries leave rhythm unavailable. Away days and future days do not lower averages.

Only ended, non-deleted work is scored. Break/rest segments, session gaps, task estimates, completion bonuses, work spikes and delay penalties do not affect alignment. Live-day results are provisional and refresh when sessions end or history changes. Located overlapping intervals count once; an overlapping interval counts as planned if any active record belongs to an issue on that day's plan. The summary explains when overlap was counted once. Timing offsets/mismatched legacy records can leave rhythm unavailable; work that cannot be assigned to a logical date invalidates both components on affected days. `workDataComplete` distinguishes complete totals from known-only quantities.

Logical dates run from the configured start boundary to the next day's start, or local midnight when start is disabled. Work crossing boundaries is split; overnight windows and weekday overrides use the daemon timezone and actual elapsed seconds across DST. With a 09:00 start, work at 07:00 belongs to the preceding logical day.

Results explicitly use `boundaryBasis: current_settings` and `algorithmVersion: day_alignment_v2`. Day rows expose timezone and resolved reporting/work-window timestamps. Historical scores can change when current boundaries, timezone, work records or retained plans change; no historical schedule snapshot is implied.

For the full field-by-field input list, formulas, interval rules, and examples, see the [Day Alignment calculation guide](day-alignment-calculation.md).

Legacy `dashboard.focus_score` and `dashboard.focus_score_range` remain separate APIs with their original calculation. The protocol 2.0 TUI uses Day Alignment instead.
