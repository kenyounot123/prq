# Ready-First Dashboard Design

Date: 2026-12-24
Status: Approved

## Summary

Spend the screen on the question the dashboard exists to answer: what can I
merge right now? The selected Paper direction is **A · The ready lane**. The
working prototype lives in [prq — ready-first directions](https://app.paper.design/file/01MAN63RKFRCN1A5CZ44WMFER7/Pa1).

The status-grouped list becomes the whole screen. Ready to merge comes first,
blocked comes second, then waiting on review and finally drafts. Ready rows say
why they can merge. Blocked rows name the failing check. The description pane,
group collapsing, tab group navigation and the selection tray are removed.

## What the dashboard shows

- **Header**: `prq`, the open pull request count, counts for non-empty groups in
  list order, the picked count while anything is checked, and sync state. At
  widths where the full header does not fit, the open count is dropped first,
  then group counts from the end of the list order.
- **Group header**: glyph, uppercase group label, count, and a right-hand caption
  (`WHY IT'S READY`, `WHY IT'S BLOCKED`, `WHAT IT NEEDS`). Captions are dropped
  when the terminal is too narrow for them.
- **Pull request row**: checkbox, short `repo#number` label, title (truncated
  with an ellipsis), a reason cell, and age. Ages remain based on `createdAt`,
  as before.
- **Ready rows**: `✓ approved` when the review is approved, otherwise
  `no review needed`. Both are the two review states the ready grouping already
  allows.
- **Blocked rows**: a second, indented line below the row names the blocker.
  When GitHub still has a failing check result, it reads
  `✗ lint / PR Title failing · 1 of 22 checks` (one entry per distinct failing
  check, with the count of failing checks over the total reported contexts).
  A changes-requested review reads `✗ changes requested`. When no check names
  are available (for example a cache filled by an older version), the line
  falls back to `✗ checks failing`.
- **Waiting rows**: `review required`, `◌ checks pending`, `checks unknown`,
  `review unknown`, or `waiting`.
- **Draft rows**: no reason cell. Drafts are always expanded.
- **Footer**: the used keys only in the compact footer: move, select, copy,
  clear while something is picked, open, refresh, help. When a selection is
  present, the right side can say `selection survives refresh` at wide widths.
  Status messages still take that right-hand slot.

A checked row has a violet checkbox and label. The cursor row is a solid violet
bar. The header shows `N picked` and the footer changes to `c copy N` and adds
`esc unselect all` and `O open N`.
There is no separate tray.

## Interaction

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move the highlight, skipping group headers |
| `Space` | Check or uncheck the highlighted pull request |
| `a` | Check all pull requests |
| `Esc` | Clear all checkboxes |
| `o` | Open the highlighted pull request |
| `O` | Open every checked pull request |
| `c` | Copy checked URLs, or the highlighted URL when none are checked |
| `C` | Copy all pull request URLs |
| `r` | Refresh |
| `?` | Toggle full key help |
| `q` | Quit |

`Tab` and `Enter` no longer do anything; group headers are not focusable. `a`
and `C` stay available in the expanded help rather than the compact footer.
The copy order follows the new display order: ready, blocked, waiting, draft.

## Data

Each pull request gains two additive, omitted-when-empty JSON fields:

- `failing_checks`: distinct failing check/context names for the current
  rollup.
- `checks_total`: the number of check contexts in the rollup.

The open-pull-request GraphQL query asks `statusCheckRollup.contexts(first:
100)` for `CheckRun` name/conclusion and `StatusContext` context/state. Check
runs are failing for `FAILURE`, `TIMED_OUT`, `ACTION_REQUIRED` and
`STARTUP_FAILURE`; status contexts for `FAILURE` or `ERROR`. Names are
deduplicated. Old caches load unchanged because the fields are additive and
optional.

## Rendering and scrolling

The detail pane, its layout calculation, and its rendering are removed. The
list has the full content width at every terminal width. Group order now comes
from `app.StatusGroups()` so the header, rows and copy order cannot drift apart.

A blocked pull request occupies a row plus its blocker line. Scroll position is
computed over those visual lines, keeping both the cursor row and its blocker
line visible. When the cursor is the first pull request in a group and there is
room, its group header scrolls into view with it.

## Out of scope

Search or filtering, per-check detail beyond the failing names, fetching the
description for display, GitHub writes, and changing the copy transfer format
(URLs, one per line) are unchanged.
