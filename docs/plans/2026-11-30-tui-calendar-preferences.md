TUI calendar preferences
- Persist calendarHeatmap (default false) and calendarMetric (focus_score or working_time, default focus_score) through existing core settings.
- Load daily metrics alongside calendar scores, keep both in snapshot caches, wire Today and Summary Calendar.
- Share boxed-day rendering; shade populated, non-away, non-future days using selected metric (working time uses green shades up to 8h, then yellow through red at 24h). Preserve selected/today borders.
- Format work as HhMMm in boxes (compact boxes use rounded hours when necessary); use hours/minutes in compact week.
- Add tests for persistence, settings controls, durations, empty/future/away days, narrow layout and dialog consistency. Run unit tests and patch checks.
