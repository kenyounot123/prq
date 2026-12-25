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
	maxLabelWidth  = 18
	labelGap       = 1
	whyColumnWidth = 17
	whyGap         = 1
	ageColumnWidth = 5
)

const blankLine = -1

func (m Model) listLines(rows []listRow) []int {
	lines := make([]int, 0, len(rows)+len(groupPresentations))
	for index, row := range rows {
		if row.isHeader() && index > 0 {
			lines = append(lines, blankLine)
		}
		lines = append(lines, index)
	}
	return lines
}

func (m Model) listHeight() int {
	if m.detailPageVisible() {
		return 0
	}
	return m.bodyHeight()
}

func slicesIndex(values []int, want int) int {
	for index, value := range values {
		if value == want {
			return index
		}
	}
	return -1
}

func (m Model) scrolledTop() int {
	rows := m.rows()
	lines := m.listLines(rows)
	height := m.listHeight()
	if len(rows) == 0 || height <= 0 {
		return 0
	}
	bottom := slicesIndex(lines, m.selected)
	if bottom < 0 {
		return 0
	}
	top := bottom
	if m.selected > 0 && rows[m.selected-1].isHeader() {
		top = bottom - 1
	}
	offset := m.scrollTop
	if top < offset {
		offset = top
	}
	if bottom >= offset+height {
		offset = bottom - height + 1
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
	lines := m.listLines(rows)
	top := m.scrolledTop()
	end := min(len(lines), top+height)

	rendered := make([]string, 0, height)
	for _, lineIndex := range lines[top:end] {
		if lineIndex == blankLine {
			rendered = append(rendered, "")
			continue
		}
		row := rows[lineIndex]
		if row.isHeader() {
			rendered = append(rendered, m.renderGroupHeader(row.group, width))
			continue
		}
		rendered = append(rendered, m.renderPullRequestRow(
			m.pullRequests[row.pullRequestIndex], lineIndex == m.selected, labelWidth, width,
		))
	}
	return rendered
}

func (m Model) renderGroupHeader(group app.StatusGroup, width int) string {
	presentation := presentationOf(group)
	count := len(m.groupIndexes()[group])
	line := bold(presentation.color).Render(fmt.Sprintf("%s %s", presentation.glyph, presentation.label)) +
		" " + fg(mutedColor).Render(fmt.Sprint(count))
	return padTo(ansi.Truncate(line, width, "…"), width)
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

// reasonFor is the one-line answer shown in the fixed column right after the
// PR label. Blocked rows carry the name of the failing check there.
func (m Model) reasonFor(pullRequest app.PullRequest) (string, color.Color) {
	switch app.StatusGroupOf(pullRequest) {
	case app.StatusReady:
		if pullRequest.Review == app.ReviewApproved {
			return "✓ approved", greenColor
		}
		return "no review needed", secondaryColor
	case app.StatusBlocked:
		if pullRequest.Checks == app.ChecksFailing {
			names := sanitizedCheckNames(pullRequest.FailingChecks)
			switch len(names) {
			case 0:
				return "✗ checks failing", errorColor
			case 1:
				return "✗ " + names[0], errorColor
			default:
				return fmt.Sprintf("✗ %d checks failing", len(names)), errorColor
			}
		}
		if pullRequest.Review == app.ReviewChangesRequested {
			return "changes requested", errorColor
		}
		return "✗ blocked", errorColor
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

func whyBackground(pullRequest app.PullRequest) color.Color {
	switch app.StatusGroupOf(pullRequest) {
	case app.StatusReady:
		if pullRequest.Review == app.ReviewApproved {
			return lipgloss.Color("#13261D")
		}
		return lipgloss.Color("#1B2230")
	case app.StatusWaiting:
		return lipgloss.Color("#2A2416")
	case app.StatusBlocked:
		return lipgloss.Color("#2C1920")
	default:
		return nil
	}
}

func (m Model) renderPullRequestRow(pullRequest app.PullRequest, cursor bool, labelWidth, width int) string {
	checkbox := "□"
	if m.checked[pullRequest.ID] {
		checkbox = "■"
	}

	checkboxStyle := fg(mutedColor)
	if m.checked[pullRequest.ID] {
		checkboxStyle = fg(accentColor)
	}
	labelStyle := fg(secondaryColor)
	if m.checked[pullRequest.ID] {
		labelStyle = fg(accentColor)
	}
	titleText := oneLine(sanitizeTerminalText(pullRequest.Title, false))
	labelText := pullRequestLabel(pullRequest)

	// Very narrow terminals keep the checkbox and the title; there is no room
	// for the reason or age lanes.
	if width < 2+whyColumnWidth+whyGap+ageColumnWidth {
		title := padTo(truncateDisplayLine(titleText, max(0, width-2)), max(0, width-2))
		line := checkboxStyle.Render(checkbox) + " " + fg(textColor).Render(title)
		if cursor {
			return cursorStyle().Render(padTo(ansi.Strip(line), width))
		}
		return padTo(ansi.Truncate(line, width, ""), width)
	}

	available := max(0, width-2-whyColumnWidth-whyGap-ageColumnWidth)
	labelColumn := min(labelWidth+labelGap, available/2)
	titleWidth := max(0, available-labelColumn)

	label := padTo(truncateDisplayLine(labelText, max(0, labelColumn-labelGap)), labelColumn)
	title := padTo(truncateDisplayLine(titleText, titleWidth), titleWidth)
	reason, reasonColor := m.reasonFor(pullRequest)
	whyField := padTo(truncateDisplayLine(reason, whyColumnWidth), whyColumnWidth)
	age := compactAge(m.now(), pullRequest.CreatedAt)
	ageField := padLeftTo(truncateDisplayLine(age, ageColumnWidth), ageColumnWidth)

	line := checkboxStyle.Render(checkbox) + " " + labelStyle.Render(label)
	if reason != "" {
		background := whyBackground(pullRequest)
		if background != nil {
			line += lipgloss.NewStyle().Foreground(reasonColor).Background(background).Render(whyField)
		} else {
			line += fg(reasonColor).Render(whyField)
		}
	} else {
		line += whyField
	}
	line += " " + fg(textColor).Render(title) + fg(secondaryColor).Render(ageField)

	if cursor {
		return cursorStyle().Render(padTo(ansi.Strip(line), width))
	}
	return padTo(ansi.Truncate(line, width, ""), width)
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
