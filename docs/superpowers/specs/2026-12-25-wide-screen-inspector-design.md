# Wide-Screen Inspector Design

Date: 2026-12-25
Status: Approved

## Summary

The ready-first dashboard worked at 120 columns but not on a full-width
terminal: the `why` column was right-aligned, so it sat hundreds of columns
away from the PR title. With the detail pane gone, a wide screen also felt
empty. The chosen refinement is **W2 · The instrument card** from the
[wide-screen prototypes](https://app.paper.design/file/01MAN91X8S1X4VHBFA25CN2X49/Pa1).

Three changes: put `why` in a fixed column immediately after the PR label, fill
the terminal width between one-column page margins, and show the highlighted
PR's review, checks and failing-check names in a compact card beside the list.

## The why column

Rows are ordered checkbox, PR label, `why`, title, age. The `why` lane is fixed
at 17 columns wide so all values line up near the left edge:

- Ready: `✓ approved` or `no review needed`.
- Blocked: the failing check name (for example `✗ lint / PR Title`), or
  `✗ 2 checks failing` when there are several. Changes requested reads
  `changes requested` in coral. The old indented explanation line is gone.
- Waiting: `review required`, `◌ checks pending`, `checks unknown`,
  `review unknown`, or `waiting`.
- Draft: an empty `why` lane.

The reason has a low-contrast tinted background by group (green tint for an
approval, slate for no review needed, amber for waiting, coral for blocked).
Checked rows keep their accent checkbox and label; the cursor row stays a solid
violet bar.

## Wide and narrow layout

The workspace uses the terminal width minus a one-column page margin on each
side. Extra width goes to the flexible list rather than opening gaps between
the label and its reason.

At content widths of 130 columns or more, the list gets the remaining width and
a 37-column inspector card sits beside it, separated by two columns. Below 130
columns the inspector is hidden and the list uses the full content width.
Pressing `d` toggles the inspector: on a wide screen it hides/shows the rail,
and on a narrow screen it swaps the list for an on-demand detail page drawn
from the same card content. The mode is `detailsAuto` by default (rail on wide,
detail page available on narrow) with explicit shown/hidden overrides after the
first `d` press.

The existing header and footer responsive trimming applies to the full content
width. The compact footer adds `d details`; the expanded help does too.

## The inspector card

A rounded one-cell border, a one-cell inner margin and the dark panel fill
frame 33-column content. The card contains:

1. `INSPECTOR` and `selected PR` on a justified line.
2. The highlighted PR's short label, its group glyph and lowercase group name,
   then its title wrapped by words (not at hyphens inside an identifier).
3. Two side-by-side state tiles: `REVIEW` with its value (`○ required`,
   `✓ approved`, `changes requested`, `no review needed`, `unknown`) and
   `CHECKS` with its value (`✓ passing`, `◌ pending`, `none`, `unknown`, or
   `<n> of <total> failing`; a coral `✗` joins the CHECKS label when failing).
4. `FAILING CHECKS` and the distinct failing check names, one per wrapped line
   (comma-separated when there are several). If there are no names it shows
   `✗ names unavailable` for a failing rollup, otherwise `✓ none`.
5. A hairline, then `o open on GitHub`.

The card intentionally does not include the description, branch, URL, or
timestamps; the user picked review and checks state plus failing check names.
Descriptions remain one keypress away in GitHub via `o`.

The value text is larger where the terminal allows it; all other typography
stays 14px-equivalent JetBrains Mono with the existing palette. On a 300-column
terminal the workspace fills 298 columns: one column of margin on each side, a
259-column list, a two-column gap and the 37-column inspector.

## Data and interaction

No GitHub query or model field changes are needed; the previous round's
`failing_checks` and `checks_total` feed the card. `d` is a new key. All
existing selection and copy behavior is unchanged.

## Verification

- Wide, full-width and narrow golden views cover 157, 300 and 80 columns.
- Tests cover full-width expansion and page margins, the anchored why order,
  the inspector's review/check/failing content, and `d` toggling the rail or
  narrow detail page.
- The terminal-size sweep still renders exact-width, exact-height frames at
  every tested size.
- `gofmt`, `go vet`, `go test -race ./...`, `go build ./cmd/prq`.
