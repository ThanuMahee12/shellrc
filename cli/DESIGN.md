# shellrc dashboard: design

## Look and feel
- Calm and dense, like k9s or lazygit. Clear sections, no decoration that doesn't help.
- One accent colour (cyan) for the title and the selected item. Green: OK. Amber: needs attention. Red: failed. Dim grey: secondary text.
- Colour is never the only signal. Pair it with a symbol: ✓ ✗ !.
- Dark theme by default. Respect NO_COLOR, and print plain text when output is not a terminal.
- Works from 80 columns. Narrow windows drop secondary columns, not key information.

## Main screen

    |__ShellRC__|  ◆ shellrc  v0.1.0 · windows/amd64 · label: bench-dev       ● synced 09:41
    ──────────────────────────────────────────────────────────────────────────────────────────
     Hosts                 │  Configuration                    │  Status
     ─────────────────────┼───────────────────────────────────┼───────────────────────────
     42 total              │  ✓ cw.config          31 blocks   │  ✓ ssh config includes
     38 cw · 2 personal    │  ✓ personal.config     2 blocks   │    shellrc.config
      2 shared             │  ✓ shared.config       1 block    │  – database not connected
                           │  ✗ shellrc.config     missing     │
    ──────────────────────────────────────────────────────────────────────────────────────────
     Recent activity
      09:41  generated cw, personal, shared            (you)
      09:12  imported 33 hosts from ssh/shared         (you)
    ──────────────────────────────────────────────────────────────────────────────────────────
     [m] menu  [g] generate  [s] sync  [h] hosts  [/] filter  [?] help  [q] quit

- Header: banner, name, version, platform, machine label, last sync time.
- Three panels (hosts, configuration, status). Side by side when wide, stacked when narrow.
- Recent activity: from the change_log table once it is written.
- Footer: the key bar, always visible.

## Screens
1. Dashboard: the default view when `shellrc` runs.
2. Menu (m): a filterable list of actions, each with its shortcut.
3. Hosts (h): a table with name, kind, usage, hostname, login, proxy. Arrows move, / filters, enter shows detail, esc goes back.
4. Host detail: every field, with logins and sudo accounts.
5. Generate: each file and its block count, then the result: success, or the hosts that failed `ssh -G`.
6. Sync: the source, the number of rows, validation errors with row numbers, and whether anything was written.
7. Help (?): every key, grouped by screen.

## Interaction rules
- esc always goes back one level. q quits from the dashboard, and asks first when a job is running.
- Long jobs (generate, sync) run in the background, with a spinner and elapsed time.
- Destructive actions ask for confirmation, with "no" as the default.
- Errors appear in the message line in amber, with the next step (for example: "fix row 12, then run sync again").

## States
- Empty: no database, or nothing generated. Each panel says what to do next, with the command.
- Loading: a spinner in place of the number.
- Error: the panel shows the error; the status line stays readable.
- Not connected: a neutral "–", never a failure.

## Components (Bubble Tea and Bubbles)
- Panels: Lip Gloss borders and fixed widths, redrawn on resize.
- Menu and host table: bubbles/list and bubbles/table.
- Filter: the built-in list filter.
- Key bar and help: bubbles/help, with the full list on ?.
- Spinner and progress: bubbles/spinner and bubbles/progress.
- Confirmation: a one-line prompt in the message area.

## Accessibility and safety
- Every action has a key and a menu entry. Nothing needs a mouse.
- Symbols and words appear together, so the screen reads with colour off.
- Secrets never appear on screen. No key contents. Service-account names only on the host detail screen.

## Build order
1. Dashboard layout with real data from the status and generated files.
2. Menu and navigation.
3. Hosts table and detail, once the database is read.
4. Generate and sync screens with progress.
5. Help, confirmations, and empty and error states.
