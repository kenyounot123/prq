package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

var inspectorPanelColor = lipgloss.Color("#161A24")
var inspectorTileColor = lipgloss.Color("#1C2231")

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
	return m.detailsVisible() && m.inspectorWide()
}

func (m Model) detailPageVisible() bool {
	return m.detailsVisible() && !m.inspectorWide()
}

func (m Model) listWidth() int {
	if m.railVisible() {
		return max(0, m.contentWidth()-inspectorGap-inspectorWidth)
	}
	return m.contentWidth()
}

func (m Model) renderDetailPage(width, height int) []string {
	return m.renderInspector(width, height)
}

// renderInspector draws the selected PR's review, checks and failing-check
// names inside a small card. At wide widths it is the right rail; at narrow
// widths the same card is the on-demand detail page.
func (m Model) renderInspector(width, height int) []string {
	innerWidth := max(1, width-4)
	content := m.inspectorContent(innerWidth)

	framed := make([]string, 0, len(content)+2)
	framed = append(framed, fg(ruleColor).Render("╭"+strings.Repeat("─", max(0, width-2))+"╮"))
	panel := lipgloss.NewStyle().Background(inspectorPanelColor)
	for _, line := range content {
		line = padTo(truncateDisplayLine(line, innerWidth), innerWidth)
		framed = append(framed, fg(ruleColor).Render("│")+" "+panel.Render(line)+" "+fg(ruleColor).Render("│"))
	}
	framed = append(framed, fg(ruleColor).Render("╰"+strings.Repeat("─", max(0, width-2))+"╯"))
	return fitLines(framed, width, height)
}

func (m Model) inspectorContent(width int) []string {
	if width <= 0 {
		return nil
	}
	pullRequest, ok := m.selectedPullRequest()
	if !ok {
		return []string{
			fg(mutedColor).Render("INSPECTOR"),
			"",
			fg(secondaryColor).Render("No pull request selected."),
		}
	}

	presentation := presentationOf(app.StatusGroupOf(pullRequest))
	lines := []string{
		justify(fg(mutedColor).Render("INSPECTOR"), fg(mutedColor).Render("selected PR"), width),
		"",
		bold(accentColor).Render(truncateDisplayLine(pullRequestLabel(pullRequest), width)) +
			"  " + fg(presentation.color).Render(strings.ToLower(presentation.glyph+" "+presentation.label)),
	}

	title := oneLine(sanitizeTerminalText(pullRequest.Title, false))
	for _, line := range wrapText(title, width) {
		lines = append(lines, fg(textColor).Render(line))
	}
	lines = append(lines, "")

	reviewValue, reviewColor := reviewInspectorValue(pullRequest)
	checksLabel, checksValue, checksValueColor := checksInspectorValue(pullRequest)
	labelLine, valueLine := inspectorTiles(width, reviewValue, reviewColor, checksLabel, checksValue, checksValueColor, pullRequest.Checks == app.ChecksFailing)
	lines = append(lines, labelLine, valueLine, "")

	lines = append(lines, fg(mutedColor).Render("FAILING CHECKS"))
	failing := sanitizedCheckNames(pullRequest.FailingChecks)
	if len(failing) == 0 {
		if pullRequest.Checks == app.ChecksFailing {
			lines = append(lines, fg(errorColor).Render("✗ names unavailable"))
		} else {
			lines = append(lines, fg(secondaryColor).Render("✓ none"))
		}
	} else {
		for _, line := range wrapText(strings.Join(failing, ", "), width) {
			lines = append(lines, fg(errorColor).Render("✗ "+line))
			if len(lines) > 12 {
				break
			}
		}
	}
	lines = append(lines, "", fg(ruleColor).Render(strings.Repeat("─", width)), "")
	lines = append(lines, bold(textColor).Render("o")+" "+fg(secondaryColor).Render("open on GitHub"))
	return lines
}

func reviewInspectorValue(pullRequest app.PullRequest) (string, color.Color) {
	switch pullRequest.Review {
	case app.ReviewApproved:
		return "✓ approved", greenColor
	case app.ReviewChangesRequested:
		return "changes requested", errorColor
	case app.ReviewRequired:
		return "○ required", amberColor
	case app.ReviewNone:
		return "no review needed", secondaryColor
	default:
		return "unknown", mutedColor
	}
}

func checksInspectorValue(pullRequest app.PullRequest) (label, value string, valueColor color.Color) {
	switch pullRequest.Checks {
	case app.ChecksPassing:
		return "CHECKS", "✓ passing", greenColor
	case app.ChecksFailing:
		names := sanitizedCheckNames(pullRequest.FailingChecks)
		switch {
		case len(names) > 0 && pullRequest.ChecksTotal > 0:
			return "CHECKS ✗", fmt.Sprintf("%d of %d failing", len(names), pullRequest.ChecksTotal), errorColor
		case len(names) > 0:
			return "CHECKS ✗", fmt.Sprintf("%d failing", len(names)), errorColor
		default:
			return "CHECKS ✗", "failing", errorColor
		}
	case app.ChecksPending:
		return "CHECKS", "◌ pending", amberColor
	case app.ChecksNone:
		return "CHECKS", "none", mutedColor
	default:
		return "CHECKS", "unknown", mutedColor
	}
}

// inspectorTiles renders the two small state tiles side by side. It returns
// two already-styled lines of exactly width columns.
func inspectorTiles(width int, review string, reviewColor color.Color, checksLabel, checks string, checksColor color.Color, checksFailing bool) (string, string) {
	if width < 20 {
		labelLine := fg(mutedColor).Render("REVIEW") + " " + fg(reviewColor).Render(review)
		valueLine := fg(mutedColor).Render("CHECKS") + " " + fg(checksColor).Render(checks)
		return truncateStyled(labelLine, width), truncateStyled(valueLine, width)
	}
	leftWidth := (width + 1) / 2
	rightWidth := width - leftWidth - 1
	if rightWidth < 8 {
		rightWidth = max(0, width-leftWidth-1)
	}

	background := lipgloss.NewStyle().Background(inspectorTileColor)
	leftLabel := background.Foreground(mutedColor).Render(padTo("REVIEW", leftWidth))
	labelColor := mutedColor
	if checksFailing {
		labelColor = errorColor
	}
	rightLabel := background.Foreground(labelColor).Render(padTo(checksLabel, rightWidth))
	labelLine := leftLabel + " " + rightLabel

	leftValue := background.Foreground(reviewColor).Render(padTo(truncateDisplayLine(review, leftWidth), leftWidth))
	rightValue := background.Foreground(checksColor).Render(padTo(truncateDisplayLine(checks, rightWidth), rightWidth))
	valueLine := leftValue + " " + rightValue
	return labelLine, valueLine
}

func truncateStyled(line string, width int) string {
	if width <= 0 {
		return ""
	}
	return padTo(truncateDisplayLine(line, width), width)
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
