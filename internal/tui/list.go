package tui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

const (
	maxLabelWidth  = 18
	labelGap       = 1
	whyColumnWidth = 17
	whyGap         = 1
	ageColumnWidth = 5
)

type listPane struct {
	margin, width, trailing int
}

func (p listPane) total() int { return p.margin + p.width + p.trailing }

func (p listPane) row(on surface, line string) string {
	line = ansi.Truncate(line, p.width, "…")
	return on.blank(p.margin) + line + on.blank(p.width-ansi.StringWidth(line)+p.trailing)
}

func (m Model) renderListPane(pane listPane, height int) []string {
	if len(m.pullRequests) == 0 {
		return fitLines(m.renderBlankLane(pane), pane.total(), height)
	}
	rows := m.rows()
	layout := m.layout(rows, height)
	var lines []string
	if layout.pinned {
		lines = append(m.renderRegion(layout.lane, rows, pane), "")
	}
	return fitLines(append(lines, m.renderRegion(layout.rest, rows, pane)...), pane.total(), height)
}

func (m Model) renderBlankLane(pane listPane) []string {
	t := m.theme()
	quiet := surface{fill: t.panelFill}
	switch {
	case m.loading || m.refreshing && m.fetchedAt.IsZero():
		return []string{pane.row(quiet, quiet.bold(t.text).Render("◌ Loading pull requests…"))}
	case m.refreshErr != nil && !m.stale:
		refreshError := sanitizeTerminalText(m.refreshErr.Error(), false)
		return []string{
			pane.row(quiet, quiet.bold(t.blocked).Render(truncateLine("✗ Refresh failed: "+refreshError, pane.width))),
			pane.row(quiet, quiet.ink(t.text).Render("  Press r to retry or q to quit.")),
		}
	}
	return []string{pane.row(quiet, quiet.bold(t.text).Render("No open pull requests."))}
}

func (m Model) renderEmptyLane(pane listPane) []string {
	t, presentation := m.theme(), presentationOf(app.StatusReady)
	quiet := surface{fill: t.panelFill}
	return []string{
		pane.row(quiet, quiet.bold(t.secondary).Render(presentation.glyph+" "+presentation.label)+quiet.ink(t.muted).Render(" 0")),
		pane.row(quiet, quiet.ink(t.text).Render("  No pull requests ready to merge.")),
	}
}

func (m Model) renderRegion(r region, rows []listRow, pane listPane) []string {
	if len(r.lines) == 0 {
		return m.renderEmptyLane(pane)
	}

	above, below := r.hidden(rows)
	var lines []string
	if r.heading {
		var cues []string
		if above > 0 {
			cues = append(cues, fmt.Sprintf("↑ %d more", above))
		}
		if below > 0 && !r.moreRow {
			cues = append(cues, fmt.Sprintf("↓ %d more", below))
		}
		group := rows[r.lines[min(r.top, len(r.lines)-1)]].group
		lines = append(lines, m.renderPinnedHeading(group, strings.Join(cues, "  "), above > 0, pane))
	}
	labelWidth := m.labelColumnWidth(rows)
	visible := r.visible()
	for index, line := range visible {
		orphaned := line != blankLine && rows[line].isHeader() && index == len(visible)-1
		switch {
		case line == blankLine || orphaned:
			lines = append(lines, "")
		case rows[line].isHeader():
			lines = append(lines, pane.row(surface{}, m.headingText(rows[line].group)))
		default:
			lines = append(lines, m.renderPullRequestRow(
				m.pullRequests[rows[line].pullRequestIndex], line == m.selected, labelWidth, pane,
			))
		}
	}
	if r.moreRow {
		last := visible[len(visible)-1]
		lines = append(lines, m.renderMoreRow(last != blankLine && rows[last].group == app.StatusReady, below, pane))
	}
	return lines
}

func (m Model) renderMoreRow(inLane bool, below int, pane listPane) string {
	cue := ""
	if below > 0 {
		cue = fmt.Sprintf("↓ %d more", below)
	}
	if inLane {
		return m.cueRow(surface{fill: m.theme().readyFill}, "", cue, false, pane)
	}
	return m.cueRow(surface{}, "", cue, below > 0, pane)
}

func (m Model) cueRow(on surface, heading, cue string, ruled bool, pane listPane) string {
	t := m.theme()
	if cue != "" {
		cue = ansi.Truncate(" "+cue, pane.width, "…")
	}
	room := pane.width - ansi.StringWidth(cue)
	heading = ansi.Truncate(heading, room, "…")
	if heading != "" && ansi.StringWidth(heading) < room {
		heading += on.blank(1)
	}
	gap := room - ansi.StringWidth(heading)
	filler := on.blank(gap)
	if ruled {
		filler = on.ink(t.rule).Render(strings.Repeat("─", gap))
	}
	return pane.row(on, heading+filler+on.ink(t.secondary).Render(cue))
}

func (m Model) headingText(group app.StatusGroup) string {
	t, page, presentation := m.theme(), surface{}, presentationOf(group)
	return page.bold(m.reasonColor(group)).Render(presentation.glyph+" "+presentation.label) +
		page.ink(t.muted).Render(fmt.Sprintf(" %d", len(m.groupIndexes()[group])))
}

func (m Model) renderPinnedHeading(group app.StatusGroup, cue string, ruled bool, pane listPane) string {
	if group != app.StatusReady {
		return m.cueRow(surface{}, m.headingText(group), cue, ruled, pane)
	}
	t, presentation := m.theme(), presentationOf(group)
	lane := surface{fill: t.readyFill}
	text := fmt.Sprintf("%s %s %d ", presentation.glyph, presentation.label, len(m.groupIndexes()[group]))
	if m.stale {
		return m.cueRow(lane, lane.bold(t.ready).Render(text), cue, false, pane)
	}
	banner := surface{fill: t.ready}
	row := m.cueRow(lane, banner.bold(t.onReady).Render(text), cue, false, listPane{width: pane.width, trailing: pane.trailing})
	return banner.blank(pane.margin) + row
}

func (m Model) headerCountColor(group app.StatusGroup) color.Color {
	if group == app.StatusReady && len(m.groupIndexes()[group]) > 0 {
		return m.theme().ready
	}
	return m.theme().secondary
}

func (m Model) reasonColor(group app.StatusGroup) color.Color {
	if group == app.StatusReady {
		return m.theme().ready
	}
	return m.theme().secondary
}

// The marker is a glyph and not only a fill so that focus survives NO_COLOR.
func (m Model) renderFocusMarker(on surface, focused bool, margin int) string {
	if !focused || margin == 0 {
		return on.blank(margin)
	}
	return on.ink(m.theme().accent).Render(padTo("▌", margin))
}

func pullRequestLabel(pullRequest app.PullRequest) string {
	repository := sanitizeTerminalText(pullRequest.Repository, false)
	if _, name, ok := strings.Cut(repository, "/"); ok {
		repository = name
	}
	return fmt.Sprintf("%s#%d", oneLine(repository), pullRequest.Number)
}

func (m Model) labelColumnWidth(rows []listRow) int {
	longest := 0
	for _, row := range rows {
		if row.isHeader() {
			continue
		}
		longest = max(longest, ansi.StringWidth(pullRequestLabel(m.pullRequests[row.pullRequestIndex])))
	}
	return min(longest, maxLabelWidth)
}

// reasonFor is the one-line answer shown in the fixed column right after the
// PR label. Blocked rows carry the name of the failing check there.
func reasonFor(pullRequest app.PullRequest) string {
	switch app.StatusGroupOf(pullRequest) {
	case app.StatusReady:
		if pullRequest.Review == app.ReviewApproved {
			return "✓ approved"
		}
		return "no review needed"
	case app.StatusBlocked:
		if pullRequest.Checks == app.ChecksFailing {
			names := sanitizedCheckNames(pullRequest.FailingChecks)
			switch len(names) {
			case 0:
				return "✗ checks failing"
			case 1:
				return "✗ " + names[0]
			default:
				return fmt.Sprintf("✗ %d failing", len(names))
			}
		}
		if pullRequest.Review == app.ReviewChangesRequested {
			return "changes requested"
		}
		return "✗ blocked"
	case app.StatusWaiting:
		switch {
		case pullRequest.Checks == app.ChecksPending:
			return "◌ checks pending"
		case pullRequest.Checks == app.ChecksUnknown:
			return "checks unknown"
		case pullRequest.Review == app.ReviewRequired:
			return "review required"
		case pullRequest.Review == app.ReviewUnknown:
			return "review unknown"
		}
		return "waiting"
	default:
		return ""
	}
}

func (m Model) renderPullRequestRow(pullRequest app.PullRequest, focused bool, labelWidth int, pane listPane) string {
	t, width := m.theme(), pane.width
	group := app.StatusGroupOf(pullRequest)
	checked := m.checked[pullRequest.ID]

	row := surface{}
	if group == app.StatusReady {
		row.fill = t.readyFill
	}
	boxColor, labelColor, titleColor, ageColor := t.muted, t.secondary, t.text, t.secondary
	whyColor := m.reasonColor(group)
	if group != app.StatusReady {
		titleColor = t.secondary
	}
	if checked {
		boxColor, labelColor = t.accent, t.accent
	}
	titleStyle := surface.ink
	if focused {
		titleStyle = surface.bold
		titleColor = t.text
		if !checked {
			boxColor = t.secondary
		}
		row.fill = t.focusFill
	}

	checkbox := "□"
	if checked {
		checkbox = "■"
	}
	titleText := oneLine(sanitizeTerminalText(pullRequest.Title, false))
	fit := func(text string, width int) string {
		return padTo(truncateDisplayLine(text, max(0, width)), max(0, width))
	}
	finish := func(line string) string {
		return m.renderFocusMarker(row, focused, pane.margin) + ansi.Truncate(line, width, "") + row.blank(pane.trailing)
	}
	box := row.ink(boxColor).Render(checkbox + " ")

	// Very narrow terminals keep the checkbox and the title; there is no room
	// for the reason or age lanes.
	if width < 2+whyColumnWidth+whyGap+ageColumnWidth {
		line := box + titleStyle(row, titleColor).Render(fit(titleText, width-2))
		return finish(line)
	}

	available := max(0, width-2-whyColumnWidth-whyGap-ageColumnWidth)
	labelColumn := min(labelWidth+labelGap, available/2)
	titleWidth := max(0, available-labelColumn)

	reason := reasonFor(pullRequest)
	age := compactAge(m.now(), pullRequest.CreatedAt)
	line := box +
		row.ink(labelColor).Render(padTo(fit(pullRequestLabel(pullRequest), labelColumn-labelGap), labelColumn)) +
		row.ink(whyColor).Render(fit(reason, whyColumnWidth)) +
		row.blank(whyGap) +
		titleStyle(row, titleColor).Render(fit(titleText, titleWidth)) +
		row.ink(ageColor).Render(padLeftTo(truncateDisplayLine(age, ageColumnWidth), ageColumnWidth))
	return finish(line)
}

func sanitizedCheckNames(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	cleaned := make([]string, 0, len(names))
	for _, name := range names {
		name = oneLine(sanitizeTerminalText(name, false))
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		cleaned = append(cleaned, name)
	}
	return cleaned
}

func fitLines(lines []string, width, height int) []string {
	fitted := make([]string, height)
	for index := range fitted {
		line := ""
		if index < len(lines) {
			line = ansi.Truncate(lines[index], width, "…")
		}
		fitted[index] = padTo(line, width)
	}
	return fitted
}
