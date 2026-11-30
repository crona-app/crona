# Day Alignment design

Status: scoring weights, protocol 2.0, and current-settings history policy approved by the user. Execution method remains to be selected. This is a planning deliverable; no implementation has started.

## Intent

Replace the TUI's break-dependent interpretation of Focus Score with an estimate of alignment between recorded work, the existing daily plan, and the user's working boundaries. A high score means recorded attention followed the plan and stayed inside the intended work window. It does not establish concentration, productivity, recovery, or the quality of the resulting work.

## Agreed requirements

- Today's plan identifies where the user intended to spend attention.
- No new intention attribute on issues or plans, and no extra daily confirmation.
- Any work within the defined start/end window counts equally; no punctuality or occupancy requirement.
- Recorded breaks and unrecorded gaps do not influence alignment.
- Reuse Away mode: away days have no alignment score and do not lower averages.
- No recorded work is not assessed. Work without a plan can have rhythm information, but not a full alignment score.
- Derive results locally from existing records. Do not track user behavior or add network dependencies.

## Current implementation and constraints

`kernel/internal/core/commands/dashboard.go:ComputeFocusScoreSummary` combines estimate attainment (55 points), active-day consistency (20), break ratio (25), and overwork/no-break/spike penalties. Missing estimates remove the largest component. `ComputeFocusScoreRange` invokes it for each date.

`ComputeMetricsRange` in `checkin.go` selects ended segments by start timestamp, uses UTC date prefixes and whole-segment totals, and falls back to whole-session duration when segment work is zero. These totals cannot establish precise local-window overlap. Do not change this shared metrics pipeline as a side effect of alignment.

`SessionSegmentRepository.ListEndedInRange` filters starts, so it misses work beginning before a requested window. Use a dedicated overlap query. `DailyPlanRepository.ListByDateRange` provides the issue commitment ledger; do not reconstruct past intention from today's `Issue.TodoForDate` or call mutating plan-finalization commands while scoring.

`DayBoundarySchedule` supports local weekday overrides; start defaults to enabled midnight and end defaults to disabled midnight. The scheduler owns logical-day behavior. Settings history is not stored. Current settings cannot prove historical working hours or timezone.

TUI consumers include Today/summary facts, boxed and compact calendars, Review series/tiles/charts, command loaders, message caches, and calendar settings labels. Shared wire types are also consumed by clients outside this repository.

## Approaches

1. Replace the existing Focus Score response semantics in place. Less client work, but old clients could display an unassessed zero or a new number as the old break-dependent score.
2. **Recommended: add Day Alignment endpoints and types; move the TUI to them.** Preserve legacy Focus Score endpoints for compatibility and mark them deprecated in API documentation. More wiring, but missing components are explicit and existing clients retain their contract.
3. Show only independent percentages with no combined score. Most transparent, but loses the single calendar value the product already uses.

The user approved equal-weight scoring and current-settings historical interpretation, and selected protocol 2.0 instead of the proposed 1.9. Additive endpoints remain the proposed migration architecture; a major version bump does not itself require removing legacy methods. Other implementation details below are builder decisions for review.

## Scoring contract

For each eligible logical day, let W be recorded work seconds, P seconds attributed to issues committed in that day's retained plan ledger, and I seconds of timestamped work inside the intended work window.

- Plan alignment = 100 × P / W when W > 0 and at least one commitment exists.
- Rhythm alignment = 100 × I / W when W > 0, a valid window is configured, and every work second can be placed on the timeline.
- Approved combined score = round((plan alignment + rhythm alignment) / 2), only when both components exist. Round only at the public score boundary; retain integer seconds for ratios.
- Component values are bounded to 0–100. Zero is a valid measured result, distinct from absent.
- No estimates, completion bonuses, work-volume rewards, session-count rewards, break ratios, consistency/spike penalties, or delay penalties enter this formula.
- Days aggregate as an unweighted mean of assessed DAILY values, then round once. Do not pool time across days: a long day must not dominate short days. Aggregate components separately with their own assessed-day counts. Never silently substitute one component for the combined score.

Example: 4h recorded, 3h on planned work, all inside boundaries → plan 75, rhythm 100, combined 88. Thirty minutes fully planned and inside boundaries can also score 100; this is alignment, not a volume or completion score.

## Dates, windows, and recorded work

- Follow existing logical-day labeling: when start is enabled, reporting day D runs from its start boundary to the next date's start boundary. With start disabled, use local midnight-to-midnight for reporting only; rhythm remains unavailable.
- A 07:00 session with a 09:00 start belongs to the preceding logical day. Do not move early work into today's denominator to manufacture a punctuality penalty.
- The intended work window starts at D's start time. End after start is on D; end before start is overnight on D+1. Resolve end using the calendar weekday on which it occurs. Clip the window to the reporting interval so adjacent logical days never claim the same seconds.
- Require both schedules enabled and unequal start/end times for rhythm assessment. Disabled/incomplete/equal boundaries produce `missing_boundaries`, not a default perfect score. An enabled 00:00 start with a later enabled end is valid.
- Construct local dates with the daemon's location and weekday overrides. Use actual elapsed seconds between timestamps across DST; never assume every day is 86,400 seconds. For nonexistent/ambiguous wall times, use the scheduler's existing resolution policy and expose the resolved UTC window.
- Query ended, non-deleted parent sessions and their ended work segments by interval OVERLAP, across range edges. Break/rest segments are excluded. Split work at reporting and work-window edges. Pauses/gaps earn nothing and incur nothing.
- Count work segments, never whole-session duration as well. A segmentless legacy/manual session is usable only when its recorded duration matches its start/end span (within one second); do not turn a known break-only session into work.
- Nonzero elapsed offsets or mismatched legacy durations can establish work quantity but not its position. Preserve known quantity/issue attribution, expose `unlocatedWorkSeconds`, and withhold rhythm/combined for affected days. If all unlocated seconds belong to one confidently identified logical day, they count in that day’s W and (when attributable) P, leaving plan alignment valid but rhythm unavailable. If the parent record spans multiple candidate logical days, do not distribute its unknown seconds or repeat them in multiple daily totals: mark every intersected candidate day `workDataComplete: false`, withhold BOTH components and combined, and include `unlocated_work`. Daily seconds then describe known attributable work only, not a complete total. Candidate days come from reliable recorded parent bounds; without reliable bounds, conservatively mark all requested candidate days incomplete. The UI must not present incomplete quantities as complete day totals.
- Located overlapping work recordings are unioned by wall-clock interval and count once in total work and rhythm. An interval counts as planned if any active overlapping record is linked to an issue on that day's retained plan. Expose `overlap_counted_once` as an informational reason; overlap alone does not make a day incomplete. Unlocated work retains its existing availability rules. Deleted records are excluded; malformed timestamps fail with an actionable error, not a good score.
- V1 uses ended work only, matching the existing score's lifecycle. Current-day results are labeled provisional and refresh when sessions end or are amended/deleted. Active timer duration is not silently mixed with persisted work.

## Meaning of the existing plan

- Deduplicate issue IDs in the day's retained `DailyPlan.Entries`. Include commitments later completed, failed, carried, canceled, or cleared: they remain evidence of that day's intended attention, rather than requiring success to count.
- Membership is day-level, not inferred retroactively from the issue's current due date. A later commitment within that same retained ledger can reclassify that day's earlier recorded issue work. This is explicitly an assessment against the recorded plan, not a tamper-proof record of intention at session start.
- Missing/empty ledger means `no_plan`; an existing plan with all recorded work on other issues means plan alignment is a valid zero.
- Unplanned/ad-hoc issue work stays in W but not P. Completing a task without recorded work does not create seconds. Habit completion/check-in records do not invent work time. V1 scores the session-backed issue work the existing timer persists; no new habit timing subsystem is introduced.
- Editing or deleting recorded work/plans recomputes affected results. Reclassification after ad-hoc conversion follows the current persisted session attribution.

## Away, unknown data, and historical interpretation

- Reuse existing historical AwayDates and live Away behavior. Apply away status before scoring; show `Away`, retain raw work for inspection, omit components/combined from aggregates. Do not equate every rest-protection weekday with Away without the existing away rules saying so.
- Result status is `assessed`, `partial`, `not_assessed`, `away`, or `future`. Reason codes are `away`, `future`, `no_work`, `no_plan`, `missing_boundaries`, `unlocated_work`, and informational `overlap_counted_once`; multiple reasons can coexist.
- Approved v1 history policy: resolve ALL dates using current start/end settings and the current daemon timezone, returning `boundaryBasis: current_settings`, the timezone, and resolved daily UTC bounds. Explain in the UI/docs that historical alignment can change when settings change. Do not claim a historical snapshot that does not exist.
- Immutable historical schedules would need a separate settings-history feature. It is outside this plan; the user approved this current-settings policy.
- `no_work` is valid only when work data is complete and W is zero. Incomplete attribution must not masquerade as an empty day. Unknown requested dates are returned as explicit rows, not omitted from the range.
- The combined score is nullable. `partial` retains whichever components are valid; UI never replaces absent combined with zero, a full circle, a green calendar tile, or a connecting chart line.

## API and compatibility proposal

- Add `dashboard.day_alignment` using existing `dto.DashboardSummaryQuery` (date range only; reject nonnil repo/stream/issue filters) and `dashboard.day_alignment_range` using `dto.DateRangeQuery`.
- New shared file `shared/types/day_alignment.go`: `DayAlignmentStatus`, `DayAlignmentReason`, `DayAlignmentDay`, `DayAlignmentSummary`. No issue/plan schema changes.
- Day DTO: date, nullable score/planPercent/rhythmPercent, status, reasons, workedSeconds/plannedWorkedSeconds/insideWindowSeconds/unlocatedWorkSeconds, provisional, workDataComplete, boundaryBasis, timezone, reportStart/reportEnd/windowStart/windowEnd.
- Summary DTO: start/end, nullable score/planPercent/rhythmPercent, assessedDays/planAssessedDays/rhythmAssessedDays/awayDays/unassessedDays/futureDays, status, algorithmVersion (`day_alignment_v2`). No misleading legacy `targetWorkedSeconds`.
- Add protocol method constants; bump protocol from 1.8 to 2.0 when implementing. Keep beta release version unchanged until a separate release request. Update metadata checks and unreleased docs.
- Preserve `dashboard.focus_score`, `dashboard.focus_score_range`, their types and algorithm for older clients in this phase. Document them as legacy and do not relabel their responses as Day Alignment.
- Keep stored `calendarMetric=focus_score` as a legacy storage key for the TUI's score choice; display it as `Day Alignment` and fetch the new endpoint. `working_time` remains unchanged. Avoid an unrelated settings migration.
- New TUI on old daemon: show `Day Alignment requires protocol 2.0`; no silent fallback to the incompatible legacy calculation. Unsupported alignment does not block working-time calendars or other views. No changes to the separate Mac repository.

## TUI behavior

- Rename user-facing score labels to `Day Alignment` (short `Alignment` where space is limited). Display combined plus `Plan 75% · Rhythm 100%` in summary/detail facts.
- Away shows Away; no work shows `Not assessed`; partial shows `—` for combined plus available component and plain missing reason; future is blank/disabled. Known unassessed dates must not retain the loading ellipsis forever.
- Calendar score shading only applies to assessed combined values. True assessed zero remains a red score. Keep existing working-time labels and green-to-overtime heatmap unchanged.
- Review charts use gaps for unassessed/away/future values. Tiles and previous-period comparisons use the same daily-mean aggregate definition and assessed-day counts.
- Explain current-settings history basis and provisional ended-session data in contextual detail/help, not every calendar cell.

## Non-goals

No new issue/plan intention field; no user-behavior tracking; no inferred recovery; no changes to accountability, delay penalties, burnout indicators, generic metrics, timer authority, exports, or the Mac app. No implementing, releasing, tagging, or changing versions during this planning task.

## Review decisions and approval

1. **Approved:** equal-weight combined score with visible components; it measures attention allocation, not completion/volume.
2. **Protocol approved as 2.0.** Proposed additive endpoints retain legacy Focus Score for compatibility; no removal was requested.
3. **Approved:** current-settings historical interpretation, explicitly labeled; no schedule-history storage in v1.
4. Retained day-level plan ledger membership, including later commitments; no new intention snapshots.
5. Ended work only, provisional current day, and strict missing-data handling.

## Validation intent

Test formulas and missing-vs-zero states; break-log invariance; same work split into different sessions; inside-window translation invariance; cross-boundary/midnight/DST splits; early work attribution; offsets/overlaps/legacy records; away and aggregate exclusions; settings and plan edits; IPC version/errors; old-daemon behavior; rendered calendar/summary/Review states. Use focused tests first, then `make test-unit`, `make vet`, `make release-check`, and `make test-e2e` for the new IPC methods. Review terminal captures before claiming visible UI behavior is verified.

## Builder review

A fresh reviewer checked the original design against the code. Ambiguous cross-day unlocated work invalidates both percentages on affected days. The original overlap policy was superseded by the user's clarification below.

## User clarification: located overlap is counted once

The user clarified that overlapping work recordings should count once. Located intervals are unioned; overlapping seconds count toward Plan when any active issue is present on the day's plan. Overlap is informational and no longer invalidates the day. The algorithm identifier is `day_alignment_v2`.

## Execution amendment: protocol 2.0 only

The user explicitly removed the older-daemon compatibility requirement during execution. Do not implement version probing, compatibility fallbacks, or unsupported-daemon UI. The new TUI requires protocol 2.0 and calls alignment methods directly. RPC failures use normal error presentation. This amendment overrides older-daemon steps above.
