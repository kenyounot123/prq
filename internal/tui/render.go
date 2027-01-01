package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

func (m Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	view.WindowTitle = "prq"
	view.ReportFocus = true
	return view
}

func (m Model) render() string {
	width := m.contentWidth()
	leftMargin := (m.width - width) / 2
	left, right := spaces(leftMargin), spaces(m.width-width-leftMargin)
	lines := []string{left + m.renderHeader(width) + right, left + m.renderNotice(width) + right}
	bodyHeight := m.bodyHeight()
	switch {
	case m.detailPageVisible():
		for _, line := range m.renderInspector(width, bodyHeight) {
			lines = append(lines, left+line+right)
		}
	case m.railVisible():
		inspector := m.renderInspector(inspectorWidth, bodyHeight)
		for index, line := range m.renderListPane(listPane{margin: leftMargin, width: m.listWidth(), trailing: 1}, bodyHeight) {
			lines = append(lines, line+spaces(inspectorGap-1)+inspector[index]+right)
		}
	default:
		lines = append(lines, m.renderListPane(listPane{margin: leftMargin, width: width, trailing: len(right)}, bodyHeight)...)
	}
	for _, line := range m.footerLines() {
		lines = append(lines, left+line+right)
	}
	if m.height > 0 && len(lines) > m.height {
		lines = lines[len(lines)-m.height:]
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderHeader(width int) string {
	t, page := m.theme(), surface{}
	counts := m.groupIndexes()

	syncColor := t.muted
	if m.stale {
		syncColor = t.waiting
	}
	right := page.ink(syncColor).Render(m.syncText())
	if len(m.checked) > 0 {
		right = page.bold(t.accent).Render(fmt.Sprintf("%d picked", len(m.checked))) + "  " + right
	}
	rightWidth := ansi.StringWidth(right)
	budget := max(0, width-rightWidth-2)

	var groups []app.StatusGroup
	for _, group := range app.StatusGroups() {
		if len(counts[group]) > 0 || group == app.StatusReady && len(m.pullRequests) > 0 {
			groups = append(groups, group)
		}
	}
	known := !m.fetchedAt.IsZero()
	build := func(includeOpen bool, groups []app.StatusGroup) string {
		left := page.bold(t.accent).Render("prq")
		if includeOpen && known {
			left += "  " + page.ink(t.secondary).Render(fmt.Sprintf("%d open", len(m.pullRequests)))
		}
		for _, group := range groups {
			presentation := presentationOf(group)
			left += "  " + page.ink(m.headerCountColor(group)).Render(
				fmt.Sprintf("%s %d %s", presentation.glyph, len(counts[group]), presentation.shortLabel),
			)
		}
		return left
	}

	left := build(true, groups)
	if ansi.StringWidth(left) > budget {
		left = build(false, groups)
	}
	for ansi.StringWidth(left) > budget && len(groups) > 0 {
		groups = groups[:len(groups)-1]
		left = build(false, groups)
	}
	return justify(left, right, width)
}

func (m Model) renderNotice(width int) string {
	notice, ok := m.notice()
	if !ok {
		return spaces(width)
	}
	return padLeftTo(ansi.Truncate(notice.render(m.theme()), width, "…"), width)
}

func (m Model) notice() (statusLine, bool) {
	switch {
	case m.refreshErr != nil && m.stale:
		return statusLine{text: "Refresh failed: " + m.refreshErr.Error(), kind: statusError}, true
	case m.cacheWarning != nil:
		return statusLine{text: "Warning: " + m.cacheWarning.Error(), kind: statusWarning}, true
	}
	return statusLine{}, false
}

func (m Model) syncText() string {
	synced := "never synced"
	if !m.fetchedAt.IsZero() {
		age := compactAge(m.now(), m.fetchedAt)
		if age == "now" {
			synced = "synced now"
		} else {
			synced = "synced " + age + " ago"
		}
	}
	switch {
	case m.refreshing && m.fetchedAt.IsZero():
		return "syncing…"
	case m.refreshing:
		return "refreshing · " + synced
	case m.stale:
		return "stale · " + synced
	}
	return synced
}

func justify(left, right string, width int) string {
	if width <= 0 {
		return ""
	}
	rightWidth := ansi.StringWidth(right)
	if rightWidth >= width {
		return padTo(ansi.Truncate(right, width, "…"), width)
	}
	left = ansi.Truncate(left, max(0, width-rightWidth-2), "…")
	gap := width - ansi.StringWidth(left) - rightWidth
	return left + strings.Repeat(" ", gap) + right
}

type binding struct {
	key  string
	desc string
}

func (b binding) width() int {
	return ansi.StringWidth(b.key) + 1 + ansi.StringWidth(b.desc)
}

func (b binding) render(t theme, on surface) string {
	return on.bold(t.secondary).Render(b.key) + on.ink(t.muted).Render(" "+b.desc)
}

func (m Model) copyBinding() binding {
	if len(m.checked) > 0 {
		return binding{"c", fmt.Sprintf("copy %d", len(m.checked))}
	}
	return binding{"c", "copy url"}
}

func (m Model) openCheckedBinding() binding {
	if len(m.checked) > 0 {
		return binding{"O", fmt.Sprintf("open %d", len(m.checked))}
	}
	return binding{"O", "open selected"}
}

func (m Model) footerLines() []string {
	t, page := m.theme(), surface{}
	width := m.contentWidth()
	hasStatus := m.status.text != ""
	statusText := ""
	if hasStatus {
		statusText = m.status.render(t)
	}

	if len(m.pullRequests) == 0 {
		return []string{justifyStatus(renderBindings(t, m.blankLaneBindings()), statusText, width)}
	}

	if !m.showHelp {
		bindings := []binding{
			{"↑↓", "move"},
			{"space", "select"},
			m.copyBinding(),
		}
		if len(m.checked) > 0 {
			bindings = append(bindings, binding{"esc", "unselect all"})
		}
		bindings = append(bindings, binding{"o", "open"})
		if len(m.checked) > 0 {
			bindings = append(bindings, m.openCheckedBinding())
		}
		bindings = append(bindings,
			binding{"r", "refresh"},
			binding{"d", "details"},
			binding{"?", "help"},
		)

		right := statusText
		if right == "" && len(m.checked) > 0 && width >= 100 {
			right = page.ink(t.muted).Render("selection survives refresh")
		}
		room := width
		if right != "" {
			room = max(0, width-ansi.StringWidth(right)-2)
		}
		left := renderBindings(t, fitLastBinding(bindings, room))
		return []string{justifyStatus(left, right, width)}
	}

	lines := wrapBindings(t, []binding{
		{"↑↓", "move"},
		{"space", "select"},
		{"a", "select all"},
		{"esc", "unselect all"},
		m.copyBinding(),
		{"C", "copy all URLs"},
		{"o", "open"},
		m.openCheckedBinding(),
		{"r", "refresh"},
		{"d", "details"},
		{"?", "less"},
		{"q", "quit"},
	}, width)
	for index, line := range lines {
		lines[index] = padTo(ansi.Truncate(line, width, "…"), width)
	}
	if hasStatus {
		lines = append(lines, justifyStatus("", statusText, width))
	}
	return lines
}

func (m Model) blankLaneBindings() []binding {
	bindings := []binding{{"q", "quit"}}
	if m.refreshing {
		return bindings
	}
	return append([]binding{{"r", "refresh"}}, bindings...)
}

// fitLastBinding keeps the help key visible while dropping less important
// bindings from the right when the footer is narrow.
func fitLastBinding(bindings []binding, width int) []binding {
	total := func(list []binding) int {
		sum := 2 * max(0, len(list)-1)
		for _, b := range list {
			sum += b.width()
		}
		return sum
	}
	fitted := slices.Clone(bindings)
	for len(fitted) > 1 && total(fitted) > width {
		fitted = append(fitted[:len(fitted)-2], fitted[len(fitted)-1])
	}
	return fitted
}

func justifyStatus(left, status string, width int) string {
	if width <= 0 {
		return ""
	}
	if status == "" {
		return padTo(ansi.Truncate(left, width, "…"), width)
	}
	statusWidth := ansi.StringWidth(status)
	leftWidth := ansi.StringWidth(left)
	if leftWidth+2+statusWidth > width {
		minStatusWidth := width / 2
		status = ansi.Truncate(status, min(statusWidth, max(minStatusWidth, width-leftWidth-2)), "…")
		statusWidth = ansi.StringWidth(status)
		left = ansi.Truncate(left, max(0, width-statusWidth-2), "…")
	}
	gap := width - ansi.StringWidth(left) - statusWidth
	return left + strings.Repeat(" ", gap) + status
}

func renderBindings(t theme, bindings []binding) string {
	rendered := make([]string, len(bindings))
	for index, b := range bindings {
		rendered[index] = b.render(t, surface{})
	}
	return strings.Join(rendered, "  ")
}

func wrapBindings(t theme, bindings []binding, width int) []string {
	var lines []string
	var current []binding
	currentWidth := 0
	flush := func() {
		if len(current) > 0 {
			lines = append(lines, renderBindings(t, current))
		}
		current, currentWidth = nil, 0
	}
	for _, b := range bindings {
		if len(current) > 0 && currentWidth+2+b.width() > width {
			flush()
		}
		if len(current) > 0 {
			currentWidth += 2
		}
		current = append(current, b)
		currentWidth += b.width()
	}
	flush()
	return lines
}

func (s statusLine) render(t theme) string {
	text := sanitizeTerminalText(s.text, false)
	switch s.kind {
	case statusSuccess:
		return surface{}.ink(t.ready).Render(oneLine("✓ " + text))
	case statusWarning:
		return surface{}.ink(t.waiting).Render(oneLine(text))
	default:
		return surface{}.ink(t.blocked).Render(oneLine(text))
	}
}

func (m Model) now() time.Time {
	if m.deps.Now != nil {
		return m.deps.Now()
	}
	if !m.fetchedAt.IsZero() {
		return m.fetchedAt
	}
	return time.Time{}
}

func spaces(count int) string { return strings.Repeat(" ", max(0, count)) }

func countOf(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

func padTo(value string, width int) string {
	if gap := width - ansi.StringWidth(value); gap > 0 {
		return value + strings.Repeat(" ", gap)
	}
	return value
}

func padLeftTo(value string, width int) string {
	if gap := width - ansi.StringWidth(value); gap > 0 {
		return strings.Repeat(" ", gap) + value
	}
	return value
}

func truncateLine(value string, width int) string {
	return truncateDisplayLine(oneLine(value), width)
}

func truncateDisplayLine(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(value) <= width {
		return value
	}
	if width == 1 {
		return "…"
	}
	return ansi.Truncate(value, width, "…")
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func compactAge(now, then time.Time) string {
	if now.IsZero() || then.IsZero() || !now.After(then) {
		return "now"
	}
	age := now.Sub(then)
	switch {
	case age < time.Minute:
		return "now"
	case age < time.Hour:
		return fmt.Sprintf("%dm", int(age/time.Minute))
	case age < 24*time.Hour:
		return fmt.Sprintf("%dh", int(age/time.Hour))
	default:
		return fmt.Sprintf("%dd", int(age/(24*time.Hour)))
	}
}
