package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

func (m Model) inspectorWide() bool {
	return m.contentWidth() >= inspectorMinContentWidth
}

// detailsVisible honors an explicit d toggle; in auto mode the inspector is
// beside the list on a wide screen and a full-width page otherwise.
func (m Model) detailsVisible() bool {
	switch m.details {
	case detailsShown:
		return true
	case detailsHidden:
		return false
	}
	return m.inspectorWide()
}

func (m Model) railVisible() bool {
	return len(m.pullRequests) > 0 && m.detailsVisible() && m.inspectorWide()
}

func (m Model) detailPageVisible() bool {
	return len(m.pullRequests) > 0 && m.detailsVisible() && !m.inspectorWide()
}

func (m Model) listWidth() int {
	if m.railVisible() {
		return max(0, m.contentWidth()-inspectorGap-inspectorWidth)
	}
	return m.contentWidth()
}

// renderInspector draws the selected PR's review, checks and failing-check
// names inside a small card. At wide widths it is the right rail; at narrow
// widths the same card is the on-demand detail page.
func (m Model) renderInspector(width, height int) []string {
	t := m.theme()
	innerWidth := max(1, width-4)
	card, border := surface{}, surface{}.ink(t.rule)
	edge, side := strings.Repeat("─", max(0, width-2)), border.Render("│")
	framed := []string{border.Render("╭" + edge + "╮")}
	for _, line := range m.inspectorContent(card, innerWidth, height-2) {
		line = ansi.Truncate(line, innerWidth, "…")
		framed = append(framed, side+card.blank(1)+line+card.blank(innerWidth-ansi.StringWidth(line)+1)+side)
	}
	return fitLines(append(framed, border.Render("╰"+edge+"╯")), width, height)
}

func (m Model) inspectorContent(card surface, width, height int) []string {
	t := m.theme()
	caption := card.ink(t.muted).Render
	pullRequest, ok := m.selectedPullRequest()
	if !ok {
		return []string{
			caption("INSPECTOR"),
			"",
			card.ink(t.secondary).Render("No pull request selected."),
		}
	}

	group := app.StatusGroupOf(pullRequest)
	presentation := presentationOf(group)
	captionGap := width - ansi.StringWidth("INSPECTOR"+"selected PR")
	lines := []string{
		caption("INSPECTOR" + spaces(max(2, captionGap)) + "selected PR"),
		"",
		card.bold(t.accent).Render(truncateDisplayLine(pullRequestLabel(pullRequest), width)) +
			card.ink(m.reasonColor(group)).Render("  "+strings.ToLower(presentation.glyph+" "+presentation.label)),
	}
	title := oneLine(sanitizeTerminalText(pullRequest.Title, false))
	for _, line := range wrapText(title, width) {
		lines = append(lines, card.ink(t.text).Render(line))
	}
	lines = append(lines, "")
	lines = append(lines, m.inspectorTiles(card, width, pullRequest)...)
	lines = append(lines, "", caption("FAILING CHECKS"))

	open := m.openBinding()
	open.desc += " on GitHub"
	footer := []string{
		"",
		card.ink(t.rule).Render(strings.Repeat("─", width)),
		"",
		open.render(t, card),
	}
	failing := card.ink(m.reasonColor(app.StatusBlocked))
	names := sanitizedCheckNames(pullRequest.FailingChecks)
	switch {
	case len(names) > 0:
		for _, line := range failingCheckLines(names, width, height-len(lines)-len(footer)) {
			lines = append(lines, failing.Render(line))
		}
	case pullRequest.Checks == app.ChecksFailing:
		lines = append(lines, failing.Render("✗ names unavailable"))
	default:
		lines = append(lines, card.ink(t.secondary).Render("✓ none"))
	}
	return append(lines, footer...)
}

func failingCheckLines(names []string, width, height int) []string {
	const mark, indent, hiddenCountHeight = "✗ ", "  ", 1
	if height <= hiddenCountHeight && len(names) > 1 {
		return []string{fmt.Sprintf("%s%d failing", mark, len(names))}
	}
	height = max(1, height)
	var lines []string
	for index, name := range names {
		var block []string
		for part, line := range wrapText(name, max(1, width-len(indent))) {
			prefix := indent
			if part == 0 {
				prefix = mark
			}
			block = append(block, prefix+line)
		}
		room := height - len(lines)
		if index < len(names)-1 {
			room -= hiddenCountHeight
		}
		if len(block) <= room {
			lines = append(lines, block...)
			continue
		}
		if index == 0 {
			lines = append(lines, truncateDisplayLine(mark+name, width))
			index++
		}
		if hidden := len(names) - index; hidden > 0 && len(lines) < height {
			lines = append(lines, fmt.Sprintf("%s+%d more", indent, hidden))
		}
		break
	}
	return lines
}

func reviewInspectorValue(pullRequest app.PullRequest) (string, app.StatusGroup) {
	switch pullRequest.Review {
	case app.ReviewApproved:
		return "✓ approved", app.StatusReady
	case app.ReviewChangesRequested:
		return "changes requested", app.StatusBlocked
	case app.ReviewRequired:
		return "○ required", app.StatusWaiting
	case app.ReviewNone:
		return "no review needed", app.StatusReady
	default:
		return "unknown", app.StatusWaiting
	}
}

func checksInspectorValue(pullRequest app.PullRequest) (label, value string, group app.StatusGroup) {
	switch pullRequest.Checks {
	case app.ChecksPassing:
		return "CHECKS", "✓ passing", app.StatusReady
	case app.ChecksFailing:
		names := sanitizedCheckNames(pullRequest.FailingChecks)
		switch {
		case len(names) > 0 && pullRequest.ChecksTotal > 0:
			return "CHECKS ✗", fmt.Sprintf("%d of %d failing", len(names), pullRequest.ChecksTotal), app.StatusBlocked
		case len(names) > 0:
			return "CHECKS ✗", fmt.Sprintf("%d failing", len(names)), app.StatusBlocked
		default:
			return "CHECKS ✗", "failing", app.StatusBlocked
		}
	case app.ChecksPending:
		return "CHECKS", "◌ pending", app.StatusWaiting
	case app.ChecksNone:
		return "CHECKS", "none", app.StatusReady
	default:
		return "CHECKS", "unknown", app.StatusWaiting
	}
}

func (m Model) inspectorTiles(card surface, width int, pullRequest app.PullRequest) []string {
	t := m.theme()
	review, reviewGroup := reviewInspectorValue(pullRequest)
	checksLabel, checks, checksGroup := checksInspectorValue(pullRequest)
	label, reviewStyle, checksStyle := card.ink(t.muted), card.ink(m.reasonColor(reviewGroup)), card.ink(m.reasonColor(checksGroup))
	if width < 20 {
		return []string{
			label.Render("REVIEW ") + reviewStyle.Render(review),
			label.Render("CHECKS ") + checksStyle.Render(checks),
		}
	}
	leftWidth := (width + 1) / 2
	rightWidth := width - leftWidth - 1
	left := func(text string) string { return padTo(truncateDisplayLine(text, leftWidth), leftWidth+1) }
	return []string{
		label.Render(left("REVIEW") + truncateDisplayLine(checksLabel, rightWidth)),
		reviewStyle.Render(left(review)) + checksStyle.Render(truncateDisplayLine(checks, rightWidth)),
	}
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		return nil
	}
	var wrapped []string
	for _, paragraph := range strings.Split(text, "\n") {
		if strings.TrimSpace(paragraph) == "" {
			wrapped = append(wrapped, "")
			continue
		}
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if ansi.StringWidth(word) > width {
				if line != "" {
					wrapped = append(wrapped, line)
					line = ""
				}
				parts := strings.Split(ansi.Wrap(word, width, ""), "\n")
				wrapped = append(wrapped, parts[:len(parts)-1]...)
				line = parts[len(parts)-1]
				continue
			}
			if line == "" {
				line = word
				continue
			}
			if ansi.StringWidth(line)+1+ansi.StringWidth(word) <= width {
				line += " " + word
				continue
			}
			wrapped = append(wrapped, line)
			line = word
		}
		if line != "" {
			wrapped = append(wrapped, line)
		}
	}
	return wrapped
}
