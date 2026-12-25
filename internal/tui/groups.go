package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/kenyounot123/prq/internal/app"
)

var (
	accentColor    = lipgloss.Color("#A992FF")
	greenColor     = lipgloss.Color("#8BE0A4")
	amberColor     = lipgloss.Color("#F5BD63")
	errorColor     = lipgloss.Color("#FF8FA3")
	mutedColor     = lipgloss.Color("#7E879B")
	secondaryColor = lipgloss.Color("#98A0B3")
	textColor      = lipgloss.Color("#E8EAF0")
	onAccentColor  = lipgloss.Color("#1D1333")
	ruleColor      = lipgloss.Color("#363B4D")
)

type groupPresentation struct {
	glyph      string
	label      string
	shortLabel string
	color      color.Color
}

var groupPresentations = [...]groupPresentation{
	app.StatusBlocked: {glyph: "✗", label: "BLOCKED", shortLabel: "blocked", color: errorColor},
	app.StatusReady:   {glyph: "●", label: "READY TO MERGE", shortLabel: "ready", color: greenColor},
	app.StatusWaiting: {glyph: "○", label: "WAITING ON REVIEW", shortLabel: "waiting", color: amberColor},
	app.StatusDraft:   {glyph: "◇", label: "DRAFT", shortLabel: "draft", color: secondaryColor},
}

func presentationOf(group app.StatusGroup) groupPresentation {
	return groupPresentations[group]
}

const headerRow = -1

type listRow struct {
	group            app.StatusGroup
	pullRequestIndex int
}

func (r listRow) isHeader() bool { return r.pullRequestIndex == headerRow }

func (m Model) groupIndexes() [][]int {
	groups := make([][]int, len(groupPresentations))
	for index, pullRequest := range m.pullRequests {
		group := app.StatusGroupOf(pullRequest)
		groups[group] = append(groups[group], index)
	}
	return groups
}

func (m Model) rows() []listRow {
	groups := m.groupIndexes()
	var rows []listRow
	for _, group := range app.StatusGroups() {
		if len(groups[group]) == 0 {
			continue
		}
		rows = append(rows, listRow{group: group, pullRequestIndex: headerRow})
		for _, index := range groups[group] {
			rows = append(rows, listRow{group: group, pullRequestIndex: index})
		}
	}
	return rows
}

func (m Model) groupedPullRequests() []app.PullRequest {
	groups := m.groupIndexes()
	ordered := make([]app.PullRequest, 0, len(m.pullRequests))
	for _, group := range app.StatusGroups() {
		for _, index := range groups[group] {
			ordered = append(ordered, m.pullRequests[index])
		}
	}
	return ordered
}

func (m Model) isNavigable(row listRow) bool {
	return !row.isHeader()
}

func (m Model) firstNavigable(rows []listRow) int {
	for index, row := range rows {
		if m.isNavigable(row) {
			return index
		}
	}
	return 0
}

func (m Model) stepCursor(rows []listRow, delta int) int {
	for index := m.selected + delta; index >= 0 && index < len(rows); index += delta {
		if m.isNavigable(rows[index]) {
			return index
		}
	}
	return m.selected
}

func (m Model) nearestNavigable(rows []listRow, index int) int {
	if len(rows) == 0 {
		return 0
	}
	index = min(max(index, 0), len(rows)-1)
	for candidate := index; candidate >= 0; candidate-- {
		if m.isNavigable(rows[candidate]) {
			return candidate
		}
	}
	for candidate := index + 1; candidate < len(rows); candidate++ {
		if m.isNavigable(rows[candidate]) {
			return candidate
		}
	}
	return 0
}

func (m Model) locatePullRequest(rows []listRow, id string) (int, bool) {
	for index, row := range rows {
		if !row.isHeader() && m.pullRequests[row.pullRequestIndex].ID == id {
			return index, true
		}
	}
	return 0, false
}
