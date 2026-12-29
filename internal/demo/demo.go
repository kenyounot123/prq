package demo

import (
	"context"
	"errors"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/app"
	"github.com/kenyounot123/prq/internal/tui"
)

var Now = time.Date(2026, 7, 30, 16, 0, 0, 0, time.UTC)

type Scenario struct {
	Name           string
	Pulls          []app.PullRequest
	Cached         bool
	RefreshPending bool
	Err            error
	Keys           []string
}

func Scenarios() []Scenario {
	base := PullRequests()
	offline := errors.New("network unavailable")
	return []Scenario{
		{Name: "focus-ready", Pulls: base, Cached: true},
		{Name: "focus-blocked", Pulls: base, Cached: true, Keys: []string{"down", "down", "down"}},
		{Name: "focus-waiting", Pulls: base, Cached: true, Keys: []string{"down", "down", "down", "down", "down", "down"}},
		{Name: "checked", Pulls: base, Cached: true, Keys: []string{"space", "down", "down", "down", "space", "down"}},
		{Name: "focus-checked", Pulls: base, Cached: true, Keys: []string{"space", "down", "down", "down", "space"}},
		{Name: "checked-one", Pulls: base, Cached: true, Keys: []string{"space"}},
		{Name: "long-checks", Pulls: base, Cached: true, Keys: []string{"down", "down", "down", "down"}},
		{Name: "inspector", Pulls: base, Cached: true, Keys: []string{"down", "down", "down", "down", "d"}},
		{Name: "many", Pulls: ManyPullRequests(36), Cached: true},
		{Name: "many-scrolled", Pulls: ManyPullRequests(36), Cached: true, Keys: repeat("down", 22)},
		{Name: "many-bottom", Pulls: ManyPullRequests(36), Cached: true, Keys: repeat("down", 35)},
		{Name: "none-ready", Pulls: withoutReady(base), Cached: true},
		{Name: "refreshing", Pulls: base, Cached: true, RefreshPending: true},
		{Name: "loading", RefreshPending: true},
		{Name: "empty", Cached: true},
		{Name: "stale", Pulls: base, Cached: true, Err: offline},
		{Name: "error", Err: offline},
	}
}

func (s Scenario) Model(width, height int) tui.Model {
	snapshot := app.Snapshot{PullRequests: s.Pulls, FetchedAt: Now.Add(-8 * time.Minute)}
	var cached *app.Snapshot
	if s.Cached {
		cached = &snapshot
	}
	done := func(context.Context, string) error { return nil }
	model := tui.NewModel(
		context.Background(),
		app.Selection{Organization: "acme", Repositories: []string{"acme/api", "acme/web"}},
		cached, nil,
		tui.Dependencies{
			Refresh: func(context.Context, app.Selection) (app.RefreshResult, error) {
				return app.RefreshResult{Snapshot: snapshot}, s.Err
			},
			Copy: done,
			Open: done,
			Now:  func() time.Time { return Now },
		},
	)
	model = Send(model, tea.WindowSizeMsg{Width: width, Height: height})
	if !s.RefreshPending {
		model = run(model, model.Init())
	}
	for _, key := range s.Keys {
		model = Send(model, keyPress(key))
	}
	return model
}

func Send(model tui.Model, msg tea.Msg) tui.Model {
	next, _ := model.Update(msg)
	return next.(tui.Model)
}

func run(model tui.Model, cmd tea.Cmd) tui.Model {
	if cmd == nil {
		return model
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, next := range batch {
			model = run(model, next)
		}
		return model
	}
	return Send(model, msg)
}

func keyPress(key string) tea.KeyPressMsg {
	switch key {
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
}

func repeat(key string, times int) []string {
	keys := make([]string, times)
	for index := range keys {
		keys[index] = key
	}
	return keys
}

func pullRequest(repository string, number int, title string, age time.Duration, review app.ReviewState, checks app.CheckState, failing ...string) app.PullRequest {
	pr := app.PullRequest{
		ID:            fmt.Sprintf("PR_%s_%d", repository, number),
		Repository:    "acme/" + repository,
		Number:        number,
		Title:         title,
		URL:           fmt.Sprintf("https://github.com/acme/%s/pull/%d", repository, number),
		CreatedAt:     Now.Add(-age),
		UpdatedAt:     Now.Add(-age / 2),
		Review:        review,
		Checks:        checks,
		FailingChecks: failing,
	}
	if checks != app.ChecksNone {
		pr.ChecksTotal = 22
	}
	return pr
}

const (
	hour = time.Hour
	day  = 24 * time.Hour
)

func PullRequests() []app.PullRequest {
	draft := pullRequest("web", 92, "Add invoice filters", 5*day, app.ReviewRequired, app.ChecksPassing)
	draft.Draft = true
	return []app.PullRequest{
		pullRequest("api", 184, "Fix session refresh", 10*day, app.ReviewApproved, app.ChecksPassing),
		pullRequest("web", 103, "Bump the date picker to 4.2", 2*day, app.ReviewNone, app.ChecksPassing),
		pullRequest("api", 177, "Return 409 when an invoice is already paid", 6*day, app.ReviewApproved, app.ChecksPassing),
		pullRequest("api", 201, "Rotate signing keys without invalidating live sessions or the refresh token cache", 3*hour, app.ReviewRequired, app.ChecksFailing, "lint / PR Title"),
		pullRequest("web", 96, "Split the billing settings page into tabs", 4*day, app.ReviewRequired, app.ChecksFailing,
			"integration / postgres-16 / ubuntu-latest / shard 3 of 8 (billing-and-invoicing)",
			"e2e_checkout_with_saved_payment_method_and_expired_card_retry",
			"deploy-preview"),
		pullRequest("web", 77, "Migrate billing webhooks", 50*hour, app.ReviewChangesRequested, app.ChecksPassing),
		pullRequest("api", 190, "Cache session lookups", 5*hour, app.ReviewRequired, app.ChecksPending),
		pullRequest("web", 85, "Trim bundle size", 26*hour, app.ReviewRequired, app.ChecksPassing),
		draft,
	}
}

func ManyPullRequests(count int) []app.PullRequest {
	titles := []string{
		"Fix session refresh", "Trim bundle size", "Cache session lookups", "Add invoice filters",
		"Paginate the audit log", "Drop the legacy export job", "Retry webhooks with jitter",
		"Show the trial end date in the account menu", "Validate VAT numbers on save",
	}
	pulls := make([]app.PullRequest, 0, count)
	for index := range count {
		repository := []string{"api", "web"}[index%2]
		review, checks := app.ReviewRequired, app.ChecksPassing
		var failing []string
		switch index % 9 {
		case 0:
			review = app.ReviewApproved
		case 1, 2:
			checks, failing = app.ChecksFailing, []string{"unit / node-22"}
		case 3:
			review = app.ReviewChangesRequested
		case 4:
			checks = app.ChecksPending
		}
		pr := pullRequest(repository, 210+index, titles[(index*4)%len(titles)], time.Duration(index+1)*7*hour, review, checks, failing...)
		pr.Draft = index%9 == 8
		pulls = append(pulls, pr)
	}
	return pulls
}

func withoutReady(pulls []app.PullRequest) []app.PullRequest {
	var rest []app.PullRequest
	for _, pr := range pulls {
		if app.StatusGroupOf(pr) != app.StatusReady {
			rest = append(rest, pr)
		}
	}
	return rest
}
