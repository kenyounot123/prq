package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

const (
	maxLabelWidth   = 12
	labelGap        = 2
	whyColumnWidth  = 18
	ageColumnWidth  = 5
	columnGapWidth  = 1
	blockedDetailIn = 2
)

// visualLine is one terminal line in the scrollable list. A blocked pull
// request occupies two: its row and an indented explanation underneath.
type visualLine struct {
	rowIndex   int
	blockedWhy bool
	blank      bool
}

func (m Model) visualLines(rows []listRow) []visualLine {
	lines := make([]visualLine, 0, len(rows)+len(rows)/3)
	for index, row := range rows {
		if row.isHeader() && index > 0 {
			lines = append(lines, visualLine{rowIndex: -1, blank: true})
		}
		lines = append(lines, visualLine{rowIndex: index})
		if row.isHeader() {
			continue
		}
		pullRequest := m.pullRequests[row.pullRequestIndex]
		if app.StatusGroupOf(pullRequest) == app.StatusBlocked {
			lines = append(lines, visualLine{rowIndex: index, blockedWhy: true})
		}
	}
	return lines
}

func (m Model) listHeight() int {
	return m.bodyHeight()
}

func (m Model) scrolledTop() int {
	rows := m.rows()
	lines := m.visualLines(rows)
	height := m.listHeight()
	if len(rows) == 0 || height <= 0 {
		return 0
	}
	topLine, bottomLine := -1, -1
	for index, line := range lines {
		if line.rowIndex == m.selected {
			if topLine < 0 {
				topLine = index
			}
			bottomLine = index
		}
	}
	if topLine < 0 {
		return 0
	}
	top := topLine
	if top > 0 && lines[top-1].rowIndex >= 0 && rows[lines[top-1].rowIndex].isHeader() {
		top--
	}
	offset := m.scrollTop
	if top < offset {
		offset = top
	}
	if bottomLine >= offset+height {
		offset = bottomLine - height + 1
	}
	return min(max(offset, 0), max(0, len(lines)-height))
}

func (m Model) renderListPane(width, height int) []string {
	var lines []string
	switch {
	case m.loading && len(m.pullRequests) == 0:
		lines = []string{fg(textColor).Render("Loading pull requests…")}
	case m.refreshErr != nil && !m.stale:
		refreshError := sanitizeTerminalText(m.refreshErr.Error(), false)
		lines = []string{
			fg(errorColor).Render(truncateLine("Refresh failed: "+refreshError, width)),
			fg(textColor).Render("Press r to retry or q to quit."),
		}
	case len(m.pullRequests) == 0:
		lines = []string{fg(textColor).Render("No open pull requests.")}
	default:
		lines = m.renderListRows(width, height)
	}
	return fitLines(lines, width, height)
}

func (m Model) renderListRows(width, height int) []string {
	rows := m.rows()
	labelWidth := m.labelColumnWidth(rows)
	visual := m.visualLines(rows)
	top := m.scrolledTop()
	end := min(len(visual), top+height)

	lines := make([]string, 0, height)
	for _, line := range visual[top:end] {
		switch {
		case line.blank:
			lines = append(lines, "")
		case line.blockedWhy:
			row := rows[line.rowIndex]
			lines = append(lines, m.renderBlockedWhy(m.pullRequests[row.pullRequestIndex], labelWidth, width))
		case rows[line.rowIndex].isHeader():
			lines = append(lines, m.renderGroupHeader(rows[line.rowIndex].group, width))
		default:
			row := rows[line.rowIndex]
			lines = append(lines, m.renderPullRequestRow(
				m.pullRequests[row.pullRequestIndex], line.rowIndex == m.selected, labelWidth, width,
			))
		}
	}
	return lines
}

func groupCaption(group app.StatusGroup) string {
	switch group {
	case app.StatusReady:
		return "WHY IT'S READY"
	case app.StatusBlocked:
		return "WHY IT'S BLOCKED"
	case app.StatusWaiting:
		return "WHAT IT NEEDS"
	default:
		return ""
	}
}

func (m Model) renderGroupHeader(group app.StatusGroup, width int) string {
	presentation := presentationOf(group)
	count := len(m.groupIndexes()[group])
	left := bold(presentation.color).Render(fmt.Sprintf("%s %s", presentation.glyph, presentation.label)) +
		" " + fg(mutedColor).Render(fmt.Sprint(count))
	caption := groupCaption(group)
	if caption == "" {
		return padTo(ansi.Truncate(left, width, "…"), width)
	}
	right := fg(mutedColor).Render(caption)
	if ansi.StringWidth(left)+2+ansi.StringWidth(right) <= width {
		return justify(left, right, width)
	}
	return padTo(ansi.Truncate(left, width, "…"), width)
}

func cursorStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(onAccentColor).Background(accentColor)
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

func (m Model) labelColumn(labelWidth, width int) int {
	rightWidth := min(whyColumnWidth+columnGapWidth+ageColumnWidth, max(0, width-3))
	available := max(0, width-2-rightWidth)
	return min(labelWidth+labelGap, available/2)
}

// reasonFor explains why a pull request is ready or what it is waiting for.
// Blocked rows carry their own second line instead of a reason cell.
func (m Model) reasonFor(pullRequest app.PullRequest) (string, color.Color) {
	switch app.StatusGroupOf(pullRequest) {
	case app.StatusReady:
		if pullRequest.Review == app.ReviewApproved {
			return "✓ approved", greenColor
		}
		return "no review needed", secondaryColor
	case app.StatusWaiting:
		switch {
		case pullRequest.Checks == app.ChecksPending:
			return "◌ checks pending", amberColor
		case pullRequest.Checks == app.ChecksUnknown:
			return "checks unknown", amberColor
		case pullRequest.Review == app.ReviewRequired:
			return "review required", amberColor
		case pullRequest.Review == app.ReviewUnknown:
			return "review unknown", mutedColor
		}
		return "waiting", amberColor
	default:
		return "", mutedColor
	}
}

func (m Model) renderPullRequestRow(pullRequest app.PullRequest, cursor bool, labelWidth, width int) string {
	checkbox := "□"
	if m.checked[pullRequest.ID] {
		checkbox = "■"
	}

	rightWidth := min(whyColumnWidth+columnGapWidth+ageColumnWidth, max(0, width-3))
	available := max(0, width-2-rightWidth)
	labelColumn := min(labelWidth+labelGap, available/2)

	label := padTo(truncateDisplayLine(pullRequestLabel(pullRequest), max(0, labelColumn-labelGap)), labelColumn)
	titleWidth := max(0, available-labelColumn)
	title := padTo(truncateDisplayLine(oneLine(sanitizeTerminalText(pullRequest.Title, false)), titleWidth), titleWidth)
	age := compactAge(m.now(), pullRequest.CreatedAt)

	checkboxStyle := fg(mutedColor)
	if m.checked[pullRequest.ID] {
		checkboxStyle = fg(accentColor)
	}
	labelStyle := fg(secondaryColor)
	if m.checked[pullRequest.ID] {
		labelStyle = fg(accentColor)
	}
	line := checkboxStyle.Render(checkbox) + " " + labelStyle.Render(label) + fg(textColor).Render(title)

	reason, reasonColor := m.reasonFor(pullRequest)
	if rightWidth >= whyColumnWidth+columnGapWidth+ageColumnWidth {
		whyField := ""
		if reason != "" {
			whyField = padLeftTo(truncateDisplayLine(reason, whyColumnWidth), whyColumnWidth)
			line += fg(reasonColor).Render(whyField)
		} else {
			line += strings.Repeat(" ", whyColumnWidth)
		}
		line += " " + fg(secondaryColor).Render(padLeftTo(truncateDisplayLine(age, ageColumnWidth), ageColumnWidth))
	} else if rightWidth > 0 {
		line += fg(secondaryColor).Render(padLeftTo(truncateDisplayLine(age, rightWidth), rightWidth))
	}
	if cursor {
		return cursorStyle().Render(padTo(ansi.Strip(line), width))
	}
	return padTo(ansi.Truncate(line, width, ""), width)
}

func (m Model) blockedDetail(pullRequest app.PullRequest) (string, string) {
	var headline []string
	suffix := ""
	if pullRequest.Checks == app.ChecksFailing {
		names := sanitizedCheckNames(pullRequest.FailingChecks)
		switch len(names) {
		case 0:
			headline = append(headline, "✗ checks failing")
		case 1:
			headline = append(headline, fmt.Sprintf("✗ %s failing", names[0]))
			if pullRequest.ChecksTotal > 0 {
				suffix = fmt.Sprintf(" · 1 of %d checks", pullRequest.ChecksTotal)
			}
		default:
			headline = append(headline, fmt.Sprintf("✗ %d checks failing: %s", len(names), strings.Join(names, ", ")))
			if pullRequest.ChecksTotal > 0 {
				suffix = fmt.Sprintf(" · %d of %d checks", len(names), pullRequest.ChecksTotal)
			}
		}
	}
	if pullRequest.Review == app.ReviewChangesRequested {
		headline = append(headline, "✗ changes requested")
	}
	if len(headline) == 0 {
		headline = append(headline, "✗ blocked")
	}
	return strings.Join(headline, " · "), suffix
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

func (m Model) renderBlockedWhy(pullRequest app.PullRequest, labelWidth, width int) string {
	heading, suffix := m.blockedDetail(pullRequest)
	indent := max(0, min(blockedDetailIn+m.labelColumn(labelWidth, width), max(0, width-1)))
	line := strings.Repeat(" ", indent) + fg(errorColor).Render(heading) + fg(mutedColor).Render(suffix)
	return padTo(ansi.Truncate(line, width, "…"), width)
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
