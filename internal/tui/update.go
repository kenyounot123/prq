package tui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/app"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	next.scroll = next.settledScroll()
	return next, cmd
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshDoneMsg:
		m.generation++
		m.status = statusLine{}
		if msg.err == nil {
			targetID := ""
			if selected, ok := m.selectedPullRequest(); ok {
				targetID = selected.ID
			}
			checked := make(map[string]bool)
			for _, pullRequest := range msg.result.Snapshot.PullRequests {
				if m.checked[pullRequest.ID] {
					checked[pullRequest.ID] = true
				}
			}
			m.checked = checked
			oldSelected := m.selected
			m.pullRequests = slices.Clone(msg.result.Snapshot.PullRequests)
			m.fetchedAt = msg.result.Snapshot.FetchedAt
			rows := m.rows()
			if index, ok := m.locatePullRequest(rows, targetID); ok {
				m.selected = index
			} else {
				m.selected = m.nearestNavigable(rows, oldSelected)
			}
			m.loading = false
			m.stale = false
			m.refreshErr = nil
			m.cacheWarning = msg.result.CacheWarning
		} else {
			m.loading = false
			m.refreshErr = msg.err
			m.stale = !m.fetchedAt.IsZero()
		}
		m.refreshing = false
	case actionDoneMsg:
		if msg.generation != m.generation {
			return m, nil
		}
		if msg.err == nil {
			m.status = statusLine{text: msg.success, kind: statusSuccess}
		} else {
			m.status = statusLine{text: fmt.Sprintf("%s failed: %v", msg.action, msg.err), kind: statusError}
		}
	case tea.WindowSizeMsg:
		firstSize := m.width == 0
		m.resize(msg.Width, msg.Height)
		if firstSize {
			return m, tea.RequestBackgroundColor
		}
	case tea.FocusMsg:
		// The terminal may have switched between light and dark meanwhile.
		return m, tea.RequestBackgroundColor
	case tea.BackgroundColorMsg:
		m.lightBackground = !msg.IsDark()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "?":
			if len(m.pullRequests) > 0 {
				m.showHelp = !m.showHelp
			}
			return m, nil
		case "d":
			if len(m.pullRequests) == 0 {
				return m, nil
			}
			if m.detailsVisible() {
				m.details = detailsHidden
			} else {
				m.details = detailsShown
			}
			return m, nil
		case "r":
			if m.refreshing {
				return m, nil
			}
			m.refreshing = true
			m.status = statusLine{}
			return m, m.refreshCmd()
		case "C":
			if len(m.pullRequests) == 0 {
				m.status = noPullRequestSelected
				return m, nil
			}
			ordered := m.groupedPullRequests()
			text := app.FormatSlackList(ordered)
			success := fmt.Sprintf("Copied %s.", countOf(len(ordered), "pull request"))
			return m, m.copyCmd(text, success)
		case "space":
			if pullRequest, ok := m.selectedPullRequest(); ok {
				if m.checked == nil {
					m.checked = make(map[string]bool)
				}
				if m.checked[pullRequest.ID] {
					delete(m.checked, pullRequest.ID)
				} else {
					m.checked[pullRequest.ID] = true
				}
				m.status = statusLine{}
			}
			return m, nil
		case "a":
			m.checked = make(map[string]bool, len(m.pullRequests))
			for _, pullRequest := range m.groupedPullRequests() {
				m.checked[pullRequest.ID] = true
			}
			m.status = statusLine{}
			return m, nil
		case "esc":
			m.checked = make(map[string]bool)
			m.status = statusLine{}
			return m, nil
		case "c":
			if len(m.checked) > 0 {
				checked := m.checkedPullRequests()
				success := fmt.Sprintf("Copied %s.", countOf(len(checked), "PR"))
				return m, m.copyCmd(app.FormatSlackList(checked), success)
			}
			pullRequest, ok := m.selectedPullRequest()
			if !ok {
				m.status = noPullRequestSelected
				return m, nil
			}
			return m, m.copyCmd(pullRequest.URL, "Copied pull request URL.")
		case "O":
			checked := m.checkedPullRequests()
			if len(checked) == 0 {
				m.status = nothingChecked
				return m, nil
			}
			success := fmt.Sprintf("Opened %s.", countOf(len(checked), "PR"))
			return m, m.openCmd(checked, success)
		case "o":
			pullRequest, ok := m.selectedPullRequest()
			if !ok {
				m.status = noPullRequestSelected
				return m, nil
			}
			return m, m.openCmd([]app.PullRequest{pullRequest}, "Opened pull request.")
		}

		switch msg.String() {
		case "down":
			m.selected = m.stepCursor(m.rows(), 1)
		case "up":
			m.selected = m.stepCursor(m.rows(), -1)
		}
	}
	return m, nil
}

var noPullRequestSelected = statusLine{text: "No pull request selected.", kind: statusWarning}

var nothingChecked = statusLine{text: "No pull requests selected.", kind: statusWarning}

func (m Model) selectedPullRequest() (app.PullRequest, bool) {
	rows := m.rows()
	if m.selected < 0 || m.selected >= len(rows) || rows[m.selected].isHeader() {
		return app.PullRequest{}, false
	}
	return m.pullRequests[rows[m.selected].pullRequestIndex], true
}

func (m Model) checkedPullRequests() []app.PullRequest {
	var checked []app.PullRequest
	for _, pullRequest := range m.groupedPullRequests() {
		if m.checked[pullRequest.ID] {
			checked = append(checked, pullRequest)
		}
	}
	return checked
}

func (m Model) refreshCmd() tea.Cmd {
	return func() tea.Msg {
		if m.deps.Refresh == nil {
			return refreshDoneMsg{err: fmt.Errorf("refresh dependency is unavailable")}
		}
		result, err := m.deps.Refresh(m.ctx, m.selection)
		return refreshDoneMsg{result: result, err: err}
	}
}

func (m Model) copyCmd(text, success string) tea.Cmd {
	return func() tea.Msg {
		if m.deps.Copy == nil {
			return actionDoneMsg{
				generation: m.generation,
				action:     "Copy",
				err:        fmt.Errorf("clipboard dependency is unavailable"),
			}
		}
		err := m.deps.Copy(m.ctx, text)
		return actionDoneMsg{
			generation: m.generation,
			action:     "Copy",
			success:    success,
			err:        err,
		}
	}
}

func (m Model) openCmd(pullRequests []app.PullRequest, success string) tea.Cmd {
	return func() tea.Msg {
		if m.deps.Open == nil {
			return actionDoneMsg{
				generation: m.generation,
				action:     "Open",
				err:        fmt.Errorf("browser dependency is unavailable"),
			}
		}
		var firstErr error
		failed := 0
		for _, pullRequest := range pullRequests {
			if err := m.deps.Open(m.ctx, pullRequest.URL); err != nil {
				failed++
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		err := firstErr
		if failed > 0 && len(pullRequests) > 1 {
			err = fmt.Errorf("%d of %d PRs: %w", failed, len(pullRequests), firstErr)
		}
		return actionDoneMsg{
			generation: m.generation,
			action:     "Open",
			success:    success,
			err:        err,
		}
	}
}
