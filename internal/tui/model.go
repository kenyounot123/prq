package tui

import (
	"context"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/app"
)

const (
	pageMargin               = 1
	summaryRows              = 1
	spacerRows               = 1
	headerRows               = summaryRows + spacerRows
	inspectorWidth           = 37
	inspectorGap             = 2
	inspectorMinContentWidth = 130
)

type statusKind int

const (
	statusSuccess statusKind = iota
	statusWarning
	statusError
)

type statusLine struct {
	text string
	kind statusKind
}

// detailsMode records the user's explicit override for the inspector. Auto
// shows the inspector beside the list on wide screens and hides it otherwise.
type detailsMode uint8

const (
	detailsAuto detailsMode = iota
	detailsShown
	detailsHidden
)

type Dependencies struct {
	Refresh func(context.Context, app.Selection) (app.RefreshResult, error)
	Copy    func(context.Context, string) error
	Open    func(context.Context, string) error
	Now     func() time.Time
}

type refreshDoneMsg struct {
	result app.RefreshResult
	err    error
}

type actionDoneMsg struct {
	generation uint64
	action     string
	success    string
	err        error
}

type Model struct {
	ctx             context.Context
	selection       app.Selection
	pullRequests    []app.PullRequest
	fetchedAt       time.Time
	loading         bool
	refreshing      bool
	stale           bool
	refreshErr      error
	cacheWarning    error
	selected        int
	checked         map[string]bool
	width           int
	height          int
	showHelp        bool
	status          statusLine
	details         detailsMode
	scroll          listScroll
	generation      uint64
	deps            Dependencies
	lightBackground bool
}

func NewModel(
	ctx context.Context,
	selection app.Selection,
	cached *app.Snapshot,
	cacheWarning error,
	deps Dependencies,
) Model {
	model := Model{
		ctx:          ctx,
		selection:    selection,
		loading:      cached == nil,
		refreshing:   true,
		cacheWarning: cacheWarning,
		checked:      make(map[string]bool),
		deps:         deps,
	}
	if cached != nil {
		model.pullRequests = slices.Clone(cached.PullRequests)
		model.fetchedAt = cached.FetchedAt
	}
	model.selected = model.firstNavigable(model.rows())
	return model
}

func (m Model) Init() tea.Cmd {
	return m.refreshCmd()
}

func (m *Model) resize(width, height int) {
	m.width = max(0, width)
	m.height = max(0, height)
}

func (m Model) contentWidth() int {
	return max(0, m.width-2*pageMargin)
}

func (m Model) chromeRows() int {
	return headerRows + len(m.footerLines())
}

func (m Model) bodyHeight() int {
	return max(0, m.height-m.chromeRows())
}
