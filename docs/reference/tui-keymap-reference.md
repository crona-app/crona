---
hosted: true
title: TUI Keymap Reference
description: Quick-reference keybindings for global navigation, dialog controls, and view-specific commands.
badge: Beta
order: 6.4
---

Crona's Terminal User Interface is keyboard-driven and context-aware. Use the footer of each pane for active key guides.

:::caution[Beta-only support actions]
The `F9` support surface is available only in beta builds. The `F6` and `F7` shortcuts remain restricted to development builds.
:::

## Global Bindings

These shortcuts remain active across most standard views:

| Key | Description |
| --- | --- |
| `1`–`5` | Switch tab: Today, Issues, Insights, Log, System |
| `[` / `]` | Cycle sub-tabs within the current tab |
| `v` | Open the view selection jump menu |
| `tab` / `shift+tab` | Cycle pane focus in the active view (Daily and Meta panes, Issues open/completed) |
| `up` / `down` | Navigate the current selection up / down |
| `?` | Toggle help overlay modal |
| `ctrl+c` | Quit TUI |
| `K` | Request local daemon shutdown |

### Tabs

The top line shows the tabs; the line under it shows the current tab's sub-tabs.

| Tab | Sub-tabs |
| --- | --- |
| `1` Today | Daily, Summary, Session (while a timer runs), Away (during rest) |
| `2` Issues | Issues, Meta |
| `3` Insights | Rollup, Momentum, Wellbeing |
| `4` Log | Sessions, Habits, Check-ins |
| `5` System | Settings, Alerts, Reports, Ops, Config, Updates, Support |

While a timer runs, only Today and Log are available. During configured rest or away mode, only Today (Away), Log, and System (Settings, Reports) are available.

The bottom line shows key hints and the active timer, and briefly shows status messages on the right.

After opening view jump with `v`, press a view mnemonic directly. For example, `g` opens **Summary** and `y` opens **History**. Use the arrow keys and `enter` to choose from the menu instead.

### Development and beta hotkeys
- `F9`: Open the support dialog (beta builds only)
- `F6`: Seed mock wellbeing and focus data (development builds only)
- `F7`: Clear the local database (development builds only)

## Duration fields and context pickers

- Sleep and screen time accept up to 24 hours per day. Bare sleep values mean hours; bare minute-field values mean minutes. Use explicit units such as `7h30m` or `450m` to avoid ambiguity. Inputs show their interpreted value and limit; invalid values remain editable and block saving.
- Single timers and manually logged sessions, including breaks, are limited to 24 hours. Daily habit durations and targets use the same ceiling. Momentum work targets allow 24h per day, 168h per week, or 744h per month. Issue estimates can span multiple days.
- Repo and stream fields immediately show a searchable list. Type to filter, use `↑` / `↓` to highlight a choice, and press Enter or Tab to confirm and advance. Left/right moves the text cursor. Select the explicit Create row to add a new name; an exact existing name never offers a duplicate Create action.
- Checkout has a final **Set context** action after choosing a repo and stream. **All streams** selects the repo alone; `ctrl+x` clears the checked-out context.

## Common Work Bindings

These apply to items in most planning tables or lists:
- `a`: Create a new entry (issue, habit, repo, stream).
- `I`: Add several issues at once. Type one `- ` line per issue (with optional `#repo/stream ~45m @fri +tag`, and indented lines for a description), press `ctrl+s` to review the parse, then `ctrl+s` again to import. While typing `#`, `+`, `~` or `@` on a `- ` line, a popup suggests repo/stream paths, tags, estimates or dates; `↑/↓` choose, `tab` or `enter` insert, and `esc` dismisses it. In the review, `space` toggles a row, `a` selects all, `enter` edits a row, and `esc` goes back to the text. Lines without `#` go to the checked-out stream, or the Inbox stream. The Inbox repo and stream are marked `system` in the scope pane and cannot be renamed or deleted; on an Inbox issue, `e` opens a move form to edit its text and pick the repo and stream it belongs in.
- `c`: Checkout selection context or open checkout modal.
- `e`: Edit the selected item.
- `d`: Change the selected issue's planning due date.
- `D`: Delete the selected item.
- `f`: Start focus session for the selected issue.
- `m`: Log manual work session or habit completion.
- `s`: Open the issue status menu, including **Abandoned**.
- `w`: Open the daily wellbeing check-in in Daily or Wellbeing.
- `W`: Toggle away mode in Daily, Wellbeing, or Away.

## View-Specific Shortcuts

### Summary
- `,` / `.`: Move the summary date backward / forward.
- `g`: Reset the summary date to today.
- `up` / `down`: Scroll a long summary.

### Daily Dashboard
On wide terminals (160 columns or more), the side column shows the calendar, a preview of the selected task or habit, and the day summary. The preview follows list selection without opening details. Short terminals reduce the calendar and preview to preserve summary space.

- `enter`: Expand the selected item's details. On smaller terminals, details replace the lower list pane.
- `esc`: Return to the lists and restore the preview/summary split.
- `←` / `→`: Browse the current filtered list while details are expanded; otherwise switch task sections.
- `↑` / `↓`, `j` / `k`: Scroll expanded details or the focused summary; otherwise move list selection.
- `S`: Expand the day summary; press again or use `esc` to return.
- `tab` / `shift+tab`: Move focus between Tasks, Habits, and the summary.
- `H`: Fold or expand Habits (`alt+1` remains an alias).
- `V`: Cycle calendar visibility (`alt+2` remains an alias).
- `C`: Open the full calendar. Focusing details or the summary shows the week in place of the month; a hidden calendar stays hidden. Saved visibility is restored on return.
- `,` / `.`: Page calendar date backward / forward.
- `g`: Reset view date to today.
- `x`: Toggle selected habit completion.
- `F`: Mark selected habit as failed.

### Active Focus Timer
- `p`: Pause running session.
- `r`: Resume paused session.
- `x`: Stop session (opens summary prompt).
- `i`: Focus active issue details.

Calendar appearance is configurable in **Settings → Calendar**. Choose **Day Alignment** or **Working Time**, and independently enable **Calendar Heatmap**. The existing `focus_score` storage value now selects Day Alignment in the TUI. These settings apply to Today’s month/week calendars and the Summary Calendar (`C`).

Day Alignment averages plan attention and rhythm percentages equally. Missing components show a dash, rather than zero or heat; Away dates remain marked Away. The Day summary shows both components and assessed-day counts. Review plots gaps for unassessed dates. Historical results use current boundary settings; today is provisional and uses ended work only. No break logging is required.

Working Time retains `2h37m` labels (shortened to fit narrow layouts) and its separate heatmap: green shades up to eight hours, then yellow through red at 24 hours. Day Alignment shading uses the assessed 0–100 value from red through yellow to green.

### Calendar Range Picker (Rollup View)
- `S`: Set range start date.
- `E`: Set range end date.
- `g`: Reset range to current week.

### Issue and Habit Detail Dialogs

The Work → Issues and Habits detail panes and their dialogs use the same contextual keys, action footers, arcs, facts, notes, and history, including habit hit rates over 7 and 30 days. Use `←` / `→` to browse the source list, `↑` / `↓` to scroll, and `esc` to return to the selected item. Field actions appear beside their data; general actions remain in the footer. Only keys supported by the source view are offered.

## Dialog & Text Form Controls

- `esc`: Cancel, dismiss, or go back.
- `ctrl+s`: Submit form data.
- `tab`: Shift focus to the next input field.
- `ctrl+e` / `ctrl+y`: Open calendar picker in date fields.
- `g`: Set date field to today.
- `c`: Clear text in selector fields.
- `left` / `right` / `enter`: Cycle options and select in popups.

### Check-ins History

Log → Check-ins shows all recorded wellbeing check-ins, newest first, across all repo/stream scopes. Each date heading includes the local creation time. The selected record's full wellbeing gauges and notes appear beside the list on larger terminals.

- `↑` / `↓`, `j` / `k`: Select a check-in.
- `/`: Search dates, ratings, or notes; `esc` clears the filter.
- `enter`: Open the full, scrollable details; `←` / `→` browses filtered records inside the dialog.
- `e`: Edit the selected check-in; its recorded date stays fixed.
- `D`: Delete the selected check-in after confirmation.
- `r`: Refresh or retry a failed load.

Editing and deletion are unavailable during protected rest. Historical actions preserve Daily's selected date. Create new check-ins from Daily.
