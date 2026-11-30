# Day Alignment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the TUI an explainable Day Alignment score based on recorded attention to existing daily commitments and time inside existing day boundaries, independent of break logging.

**Architecture:** Introduce additive alignment DTOs and RPC methods while retaining legacy Focus Score APIs. A dedicated daemon pipeline loads interval-overlapping recorded work and existing plan ledgers, resolves logical days and working windows, and applies pure per-day/aggregate math. TUI loaders, nullable display states and Review/calendar rendering consume this contract without adding issue/plan attributes.

**Tech Stack:** Go, SQLite/Bun, existing local IPC, Bubble Tea/Lip Gloss, standard `testing`.

**Spec:** `docs/superpowers/specs/2026-11-30-day-alignment-design.md` (weights, protocol 2.0, and history policy approved; execution method pending).

## Global Constraints

- No new intention attribute on issues or plans, and no extra daily confirmation.
- Any work within the defined start/end window counts equally; no punctuality or occupancy requirement.
- Recorded breaks and unrecorded gaps do not influence alignment.
- Reuse Away mode: away days have no alignment score and do not lower averages.
- No recorded work is not assessed. Work without a plan can have rhythm information, but not a full alignment score.
- Derive results locally from existing records. Do not track user behavior or add network dependencies.
- Keep the legacy Focus Score wire contract and implementation available. New methods require protocol 2.0; do not change the beta release version or create tags.
- V1 uses ended work and current boundary settings/timezone. Do not imply historical settings snapshots or silently substitute missing components.
- All direct Go commands use `GOCACHE=/tmp/crona-go-cache`. Run commands from repository root unless stated otherwise.
- This task produces documentation only. Scoring weights, protocol 2.0 and history policy are approved; select an execution method before implementing.

## Review Focus

1. Break logging, session splitting and session amendments must not arbitrarily change alignment for identical recorded work intervals (Tasks 2–3).
2. Sessions crossing query edges, local midnight, weekday overrides, DST or overnight boundaries must be split exactly once (Tasks 1–3).
3. Missing, partial, future and Away values must remain distinct from measured zero through JSON, caches, calendars and chart aggregates (Tasks 1, 3–5).
4. Current settings and retained plan edits can reclassify historical dates; expose the basis, invalidate dependent caches and do not invent historical intent (Tasks 3–5).
5. New TUI on an older daemon must explain the missing capability without blocking working-time views or showing the legacy score under a new label (Tasks 4–5).

## File map and responsibilities

- `shared/types/day_alignment.go`: public result/status/reason definitions; no additions to issue/plan structs.
- `kernel/internal/core/commands/day_alignment_math.go`: pure evaluation/aggregation and nullable rules.
- `kernel/internal/core/commands/day_alignment_windows.go`: logical/reporting windows, schedule/timezone resolution and clipping.
- `kernel/internal/core/commands/day_alignment.go`: range loader/orchestration, plan membership and read-only RPC-facing functions.
- `kernel/internal/store/repositories/alignment_work.go`: overlap reads joining non-deleted sessions and ended segments; legacy-session fallback data.
- `kernel/internal/app/handler_alignment.go`: small RPC adapter delegated from `handler_work.go`.
- `tui/internal/api/day_alignment.go`, `tui/internal/tui/commands/day_alignment.go`: clients and loads/capability state.
- `tui/internal/tui/views/summary/alignment.go`, `tui/internal/tui/views/calendar/alignment.go`: new presentation logic, avoiding further growth of large existing renderers.
- Existing composition, cache and renderer files receive narrow wiring changes; retain unrelated metrics and accountability behavior.

---

### Task 1: Define the public result contract and pure day/window math

**Files:**
- Create: `shared/types/day_alignment.go`, `shared/types/day_alignment_test.go`.
- Create: `kernel/internal/core/commands/day_alignment_math.go`, `day_alignment_math_test.go`, `day_alignment_windows.go`, `day_alignment_windows_test.go`.

**Interfaces:**
- Public `DayAlignmentDay` fields: `Date string`, `Score *int`, `PlanPercent *float64`, `RhythmPercent *float64`, `Status DayAlignmentStatus`, `Reasons []DayAlignmentReason`, `WorkedSeconds`, `PlannedWorkedSeconds`, `InsideWindowSeconds`, `UnlocatedWorkSeconds int`, `Provisional`, `WorkDataComplete bool`, `BoundaryBasis`, `Timezone`, `ReportStart`, `ReportEnd`, `WindowStart`, `WindowEnd string`; lower-camel JSON names, nullable values encoded explicitly as null.
- `DayAlignmentSummary`: `StartDate`, `EndDate`, `AlgorithmVersion string`; nullable score/components; integer assessed/plan-assessed/rhythm-assessed/away/unassessed/future counts and status. Summary `partial` means component data exists but no combined-assessed days; `away` means every nonfuture requested day is away; otherwise use assessed/not_assessed/future consistently.
- Internal `alignmentTotals`: integer total/planned/inside/unlocated seconds, `HasPlan`, `HasWindow`, `Away`, `Future`, `Provisional`, informational `Overlap`, `WorkDataComplete bool`.
- `evaluateAlignmentDay(date string, totals alignmentTotals) sharedtypes.DayAlignmentDay`.
- `aggregateAlignmentDays(start, end string, days []sharedtypes.DayAlignmentDay) sharedtypes.DayAlignmentSummary`.
- `alignmentWindows(date string, settings *sharedtypes.CoreSettings, location *time.Location) (alignmentDayWindow, error)`; window holds report/work start and end instants, timezone, and `HasWindow bool`.

- [ ] Write formula/JSON tests: `(W,P,I)=(14400,10800,14400)` → plan 75, rhythm 100, score 88; `(1800,1800,1800)` → 100; `(14400,0,7200)` with a plan → 25; `(W=0)` → null score/no_work; missing plan → null combined, rhythm 100, no_plan; absent boundary → valid plan only; away/future omit all score components; true zero JSON differs from null. Multiple missing reasons follow spec order. Incomplete data with zero known seconds is not `no_work`; range results include an explicit row for every requested date.
- [ ] Write aggregate test with two assessed days of different durations scoring 0 and 100 plus an away and an unassessed day → score 50, assessedDays 2; component sample counts reflect partial days; an all-unassessed range is null, not 0. Compute the combined mean from the unrounded daily component means, not rounded day.Score fields, to avoid double rounding. Include a fixture with daily raw scores 0.5 and 1.5: the period score is 1, not 2.
- [ ] Write window tests: UTC 09:00–18:00; start 22:00/end 06:00 next date; weekday override on the end's calendar date; disabled end; equal endpoints unavailable; start-disabled midnight reporting only; `America/New_York` 2026-03-08 spring-forward and 2026-11-01 fall-back; changed next-day start clips work window without duplicate ownership. Pin actual UTC instants, not assumed 24-hour lengths.
- [ ] Run `GOCACHE=/tmp/crona-go-cache go test ./shared/types ./kernel/internal/core/commands -run 'TestDayAlignment|TestAlignmentWindow'`; verify failures identify missing types/functions, then implement the listed interfaces and spec's exact formulas/status rules.
- [ ] Re-run the focused command; require PASS. Review component bounds and no division by zero.
- [ ] Commit only Task 1 files: `feat: define day alignment scoring contract`.

### Task 2: Load trustworthy work intervals without changing generic metrics

**Files:**
- Create: `kernel/internal/store/repositories/alignment_work.go`, `alignment_work_test.go`.
- Extend Task 1's window helper for interval splitting as needed.

**Interfaces:**
- `AlignmentWorkRecord` (repository-local exported type): `SessionID string`, `IssueID int64`, `Start, End time.Time`, `WorkSeconds int`, `Located bool`.
- `(*SessionRepository).ListAlignmentWork(ctx context.Context, userID string, since, until time.Time) ([]AlignmentWorkRecord, error)`; half-open overlap predicate `start < until && end > since`, actual parsed instants, deterministic order.
- Work-only segments joined to ended, non-deleted parent sessions. Legacy session fallback applies ONLY when the parent has no segments; break-only parents never qualify. Offset/mismatched-duration quantity is retained but unlocated as specified.
- `splitAlignmentWork(records []repositories.AlignmentWorkRecord, windows []alignmentDayWindow) ([]alignmentDayWork, error)`; `alignmentDayWork` carries clipped records and unknown cross-day placement for Task 3. `measureAlignmentIntervals` unions located spans and marks informational overlap.

- [ ] Write database tests where a session starts before `since`, ends inside; starts inside, ends after `until`; fully spans the query; touches but does not cross a boundary; is deleted; belongs to another user. Only genuine overlapping, owned, ended work must return.
- [ ] Write tests for two work segments separated by a break; zero work plus only break segments; segmentless duration-matching manual record; duration mismatch; nonzero elapsed offset; active session; malformed timestamps. Assert no segment/session double count, no fallback from rest-only to work, exact unlocated quantity, actionable errors.
- [ ] Write split tests for 08:00–10:00 against a 09:00 logical start (one hour previous day, one today), 16:00–20:00 against end 18:00 (half inside), adjacent windows, and cross-DST intervals. Located overlapping recordings are unioned and count once; overlapping seconds count as planned if any active record is on that day's plan. Unlocated work confined to a known logical day preserves plan quantity; work spanning two candidate days invalidates both components on both days without assigning the unknown quantity twice. Without reliable bounds, requested candidate days are conservatively incomplete. Pin `workDataComplete=false` and known-only quantities for these cases.
- [ ] Run `GOCACHE=/tmp/crona-go-cache go test ./kernel/internal/store/repositories ./kernel/internal/core/commands -run 'TestAlignmentWork|TestSplitAlignment'`; watch the missing-feature failure, implement, and re-run to PASS.
- [ ] Add a work/break/work fixture with identical work spans but no explicit break row: scoring inputs must be identical. Splitting a work span into adjacent sessions must preserve seconds and planned/rhythm inputs.
- [ ] Commit only Task 2 files: `feat: load interval-based work for alignment`.

### Task 3: Compute daily and range alignment from existing commitments and Away

**Files:**
- Create: `kernel/internal/core/commands/day_alignment.go`, `day_alignment_test.go`.
- Modify: `kernel/internal/core/context.go` only if an injectable location function is needed; reuse the same location source as the daemon scheduler.

**Interfaces:**
- `ComputeDayAlignmentRange(ctx context.Context, c *core.Context, input shareddto.DateRangeQuery) ([]sharedtypes.DayAlignmentDay, error)`.
- `ComputeDayAlignmentSummary(ctx context.Context, c *core.Context, input shareddto.DashboardSummaryQuery) (*sharedtypes.DayAlignmentSummary, error)`.
- One settings read and one batch plan/range-work load per range; use existing `DailyPlans.ListByDateRange` and direct read-only ledger, not `GetDailyPlan` (which can finalize failures). Resolve live Away via existing helper plus stored historical dates.
- Current timezone and settings basis explicitly returned; no new storage fields or snapshots. Plan ID membership is day-level retained ledger as specified, deduplicated; unknown/unplanned issue work remains in denominator.

- [ ] Use `newTimerTestContext` and real repositories to create 4h recorded work, 3h on retained planned IDs, window covering all work. Assert daily 75/100/88, summary consistency and algorithmVersion `day_alignment_v2`.
- [ ] Add tests: estimates/completion/failure states/session count changes do not create bonus points; inserting/removing explicit break segments between identical work spans does not change alignment; a tiny completed session counts only its duration.
- [ ] Test no plan vs plan with zero matching work; retained carried/canceled/cleared/completed ledger entries; later same-day commitment reclassifies earlier work; changing current `TodoForDate` alone never rewrites retained historical intention. No mutating commands or DB writes occur during a scoring read.
- [ ] Test historical Away and live Away, away with recorded work, all-away range, future dates, current-day provisional flag and ended-only work. Changing boundary settings/timezone intentionally recomputes history and changes explicit basis/window metadata; amendments/deletes recompute totals.
- [ ] Test unlocated single-day work yields partial/no combined with valid plan only. Cross-day unlocated work invalidates both components on every affected day and exposes incomplete known-only quantities. Cross-check that unknown quantity is not counted in multiple days. Do not propagate a partial failure as an assessed zero.
- [ ] Run `GOCACHE=/tmp/crona-go-cache go test ./kernel/internal/core/commands -run 'TestDayAlignment|TestAlignment'`; verify RED, implement the interfaces, re-run to PASS.
- [ ] Commit only Task 3 files: `feat: compute plan and rhythm day alignment`.

### Task 4: Expose new IPC methods and establish protocol compatibility

**Files:**
- Modify: `shared/protocol/methods.go`, `shared/protocol/version.go`, `scripts/check_release_metadata.sh`, `kernel/internal/app/handler_work.go`.
- Create: `kernel/internal/app/handler_alignment.go`, `handler_alignment_test.go`, `kernel/e2e/day_alignment_test.go`.
- Create: `tui/internal/api/day_alignment.go`, `day_alignment_test.go`; extend `tui/internal/api/types.go` aliases.

**Interfaces:**
- `MethodDashboardDayAlignment = "dashboard.day_alignment"`, `MethodDashboardDayAlignmentRange = "dashboard.day_alignment_range"`.
- `Client.GetDayAlignmentSummary(start, end string) (*sharedtypes.DayAlignmentSummary, error)` and `GetDayAlignmentRange(start, end string) ([]sharedtypes.DayAlignmentDay, error)`.
- Handler adapter delegates to Task 3 and existing decode/error helpers. Reject reversed/invalid ranges and nonnil unsupported scope filters rather than silently returning unfiltered results.
- Protocol becomes 2.0; legacy Focus Score routes/types/formula remain intact.

- [ ] Write JSON/handler/client tests pinning exact methods, date request envelopes, explicit nullable score fields, reason/status serialization, invalid ranges, unsupported scope filters and propagated errors. Legacy score fixture must still use the previous contract.
- [ ] Write IPC e2e fixture using existing daemon harness: seeded plan/sessions return expected components, zero and null remain distinguishable, kernel.info advertises 2.0, and legacy methods still respond.
- [ ] Run focused app/API tests, observe RED, implement adapters/constants/aliases and metadata version, and re-run to PASS.
- [ ] Run `make release-check` and `make test-e2e`; both must pass before committing. These tests touch IPC even though no transport code changes.
- [ ] Commit only Task 4 files: `feat: expose day alignment over protocol 2.0`.

### Task 5: Migrate TUI loads and nullable state without disrupting working-time calendars

**Files:**
- Create: `tui/internal/tui/commands/day_alignment.go`, `day_alignment_test.go`, `tui/internal/tui/model/day_alignment_test.go`.
- Modify: `tui/internal/api/types.go`, `tui/internal/tui/commands/load.go`, `messages.go`, `tui/internal/tui/model/core.go`, `update.go`, `layout_state.go`, `dialogs.go`, `tui/internal/tui/dispatch/messages.go`, `tui/internal/tui/views/types/main.go`.
- Extend existing loader fake responses/tests in `tui/internal/tui/commands/load_test.go` rather than introducing a second IPC harness.

**Interfaces:**
- `LoadDayAlignment(c *api.Client, start, end string, windowDays int) tea.Cmd`; `DayAlignmentLoadedMsg{Start,End string; WindowDays int; Summary *sharedtypes.DayAlignmentSummary}`.
- `LoadCalendarAlignment(c *api.Client, start, end string) tea.Cmd`; `CalendarAlignmentLoadedMsg{Start,End string; Days []sharedtypes.DayAlignmentDay; Err error}`. Range-qualified cache merges; explicit loaded-unassessed data retained.
- Snapshot `Alignment *DayAlignmentSummary` and `CalendarAlignment map[string]DayAlignmentDay`; daily/weekly/previous-window equivalents replace TUI uses of legacy score data, without reusing old score structs.
- Model capability is unknown/supported/unsupported based on parsed `kernelInfo.ProtocolVersion` (numeric major/minor comparison: 1.10 is older than 2.0, while 2.1 is newer). Do not stall other metrics while kernel info loads. Retry alignment when support becomes known; handle method-not-found as unsupported, not a legacy fallback.

- [ ] Write command/model tests asserting new methods are called, old Focus Score methods aren't used for alignment, both calendar metrics remain selectable and working-time data loads when alignment is unsupported.
- [ ] Test unknown capability transitioning to 2.0, 1.8/1.9 producing explanatory unsupported state, 2.1 supported, method-not-found, and temporary request errors with retry. Do not leave a permanent loading state or discard usable metrics.
- [ ] Test stale range responses, date changes, month cache merges, a loaded no-plan day, settings/plan/session events invalidating alignment, and previous-period data being omitted until its matching range arrives. Gate async responses with a generation key including range and scoring settings so stale settings results cannot resurrect old colors.
- [ ] Run `GOCACHE=/tmp/crona-go-cache go test ./tui/internal/tui/commands ./tui/internal/tui/model ./tui/internal/tui/dispatch ./tui/internal/api`; verify RED, implement wiring, re-run to PASS.
- [ ] Commit only Task 5 files: `feat(tui): load day alignment with explicit availability`.

### Task 6: Render Day Alignment consistently across Today, calendars and Review

**Files:**
- Create: `tui/internal/tui/views/summary/alignment.go`, `alignment_test.go`, `tui/internal/tui/views/calendar/alignment.go`, `alignment_test.go`.
- Modify narrow call sites in: `tui/internal/tui/views/summary/render.go`, `tui/internal/tui/views/daily/collapse.go`, `tui/internal/tui/views/calendar/scores.go`, `tui/internal/tui/dialogs/controller/summary_calendar.go`, `types.go`, `tui/internal/tui/views/review/series.go`, `tiles.go`, `charts.go`, `tui/internal/tui/views/settingsmeta/rows.go`, `tui/internal/tui/views/settings/help.go`.
- Update related feature tests; use a new per-feature file rather than growing catch-all tests.

**Interfaces:**
- `RenderAlignmentFacts(theme types.Theme, summary *sharedtypes.DayAlignmentSummary, width int) []string` in summary package.
- New calendar `Alignment map[string]DayAlignmentDay` field carries explicit loaded statuses; boxed day and compact week use nullable score and assessed flag while sharing existing metric choice/layout.
- Existing stored `focus_score` setting displays as `Day Alignment`; `working_time` labels/ramp remain unchanged. Calendar colors are derived only from assessed combined values.

- [ ] Write summary tests for `Alignment 88`, `Plan 75%`, `Rhythm 100%`; no needs-breaks/balanced/overextended advice from legacy score; no-work, partial/no-plan, missing-boundary, Away, future, unsupported-daemon, incomplete known-only work data and provisional/basis explanation.
- [ ] Write calendar tests: assessed zero renders 0 with red heat; null partial renders a dash without heat; known no-work stops loading; away keeps marker; future stays disabled. Assert existing time strings (`2h37m`), green-to-overtime ramp, widths 80/66/54, compact week and selected/today borders are unchanged.
- [ ] Write Review tests: away/partial/future are NaN gaps, no connecting line over missing values, true 0 remains plotted; headline and previous-period numbers match Task 1 daily-mean definition and denominator counts. Never use legacy SessionCount as a proxy for score availability.
- [ ] Run `GOCACHE=/tmp/crona-go-cache go test ./tui/internal/tui/views/... ./tui/internal/tui/dialogs/controller`; observe RED, implement and require PASS.
- [ ] Capture Today wide/narrow, Summary Calendar, and Review using deterministic seeded data; inspect low/zero/partial/Away and a boundary-setting refresh. Include captures in final implementation report; do not claim manual validation from text-only tests.
- [ ] Commit only Task 6 files: `feat(tui): present day alignment and its components`.

### Task 7: Document semantics and complete release-facing verification

**Files:**
- Modify: `docs/api/transport.md`, `docs/api/focus-and-wellbeing.md`, `docs/reference/socket-api.md`, `docs/reference/tui-keymap-reference.md`, `docs/workflows/alerts-and-reminders.md`, `docs/changelog.md`, `docs/release.md`.
- Keep existing released beta.11 notes intact; add an Unreleased entry. Do not bump beta, tag, publish or edit the separate Mac client.

**Interfaces:** Documentation must match the public status/null/algorithmVersion contract and distinguish legacy Focus Score from Day Alignment.

- [ ] Document formulas, sample 75/100 → 88, ended-work/provisional behavior, Away and missing components, logical-date attribution, disabled boundaries, current-settings historical basis, day-level plan edits, unweighted daily averages and known partial-data limits.
- [ ] Document new RPCs, protocol 2.0 requirement and legacy endpoint availability; explain that alignment is not a measure of output quality, break compliance or sufficient work volume.
- [ ] Run the repository formatter (`make fmt`), inspect and discard only unrelated formatter changes if any, then run `make test-unit`, `make vet`, `make release-check`, `make test-e2e`, and `git diff --check`. Record exact results and any environmental skips/errors. Run configured lint as required by the repository's release workflow; fix findings in touched code.
- [ ] Review all changed call sites against spec; search remaining user-facing `Focus Score`, `needs_breaks`, `overextended`, and legacy score field access. Intentional retained references must be confined to compatibility/docs/tests and any explicitly unmigrated CLI surface.
- [ ] Commit docs and final fixes: `docs: explain day alignment semantics and compatibility`.

## Execution handoff

The user approved equal weighting and current-settings history, and selected protocol 2.0 instead of 1.9. Keep the proposed additive endpoints; a major version bump does not itself request removing legacy APIs. Execution method remains to be selected. Recommended execution is native in this session because the pipeline and UI migrations share contracts; request an independent review before integration. Subagent-driven execution is also available after the user chooses it.

## Planning self-review

- Formula, Away, missing-data, scope and no-new-attributes requirements each have an owning task.
- Boundary overlap, UTC/local attribution, partial records and old-daemon behavior have explicit fixtures.
- Public method names, DTOs and cache states are specified before their consumers.
- Historical settings are not fabricated. Current-settings history is approved; retained plan membership and ended-only live behavior remain explicit builder decisions.
- This document is a draft plan, not a passing-test report. No implementation or product test execution has occurred as part of planning.

## Builder-check outcome

The independent design reviewer identified ambiguous cross-day time attribution and overlap-weighted plan ratios. Cross-day unlocated work remains incomplete. The user's follow-up clarification supersedes the original overlap rule: located overlaps are unioned and count once, with an explanatory reason.

## Execution amendment: protocol 2.0 only

The user explicitly removed the older-daemon compatibility requirement during execution. Do not implement version probing, compatibility fallbacks, or unsupported-daemon UI. The new TUI requires protocol 2.0 and calls alignment methods directly. RPC failures use normal error presentation. This amendment overrides older-daemon steps above.
