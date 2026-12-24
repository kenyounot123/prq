package tui

import (
	"context"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/app"
)

func groupedTestModel(pullRequests ...app.PullRequest) Model {
	return NewModel(
		context.Background(),
		app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
		snapshotPointer(testSnapshot(pullRequests...)),
		nil,
		testDependencies(),
	)
}

func blockedPullRequest(id string, number int) app.PullRequest {
	pullRequest := testPullRequest(id, "acme/api", number)
	pullRequest.Checks = app.ChecksFailing
	pullRequest.FailingChecks = []string{"lint / PR Title"}
	pullRequest.ChecksTotal = 22
	return pullRequest
}

func readyPullRequest(id string, number int) app.PullRequest {
	pullRequest := testPullRequest(id, "acme/api", number)
	pullRequest.Review, pullRequest.Checks = app.ReviewApproved, app.ChecksPassing
	return pullRequest
}

func draftPullRequest(id string, number int) app.PullRequest {
	pullRequest := testPullRequest(id, "acme/api", number)
	pullRequest.Draft = true
	return pullRequest
}

func cursorAt(model Model) string {
	rows := model.rows()
	if model.selected < 0 || model.selected >= len(rows) {
		return "<none>"
	}
	row := rows[model.selected]
	if row.isHeader() {
		return "header:" + presentationOf(row.group).shortLabel
	}
	return model.pullRequests[row.pullRequestIndex].ID
}

func press(t *testing.T, model Model, key tea.Key) Model {
	t.Helper()
	return updateModel(t, model, tea.KeyPressMsg(key))
}

var (
	keyDown = tea.Key{Code: tea.KeyDown}
	keyUp   = tea.Key{Code: tea.KeyUp}
)

func TestRowsListReadyFirstThenBlockedWaitingDraft(t *testing.T) {
	model := groupedTestModel(
		testPullRequest("PR_wait_1", "acme/api", 1),
		draftPullRequest("PR_draft", 2),
		blockedPullRequest("PR_block", 3),
		testPullRequest("PR_wait_2", "acme/api", 4),
		readyPullRequest("PR_ready", 5),
	)

	var got []string
	for _, row := range model.rows() {
		if row.isHeader() {
			got = append(got, "header:"+presentationOf(row.group).shortLabel)
		} else {
			got = append(got, model.pullRequests[row.pullRequestIndex].ID)
		}
	}
	want := []string{
		"header:ready", "PR_ready",
		"header:blocked", "PR_block",
		"header:waiting", "PR_wait_1", "PR_wait_2",
		"header:draft", "PR_draft",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rows = %v, want %v (ready first, draft expanded)", got, want)
	}
}

func TestRowsHideEmptyGroups(t *testing.T) {
	model := groupedTestModel(
		blockedPullRequest("PR_block", 1),
		testPullRequest("PR_wait", "acme/api", 2),
	)

	var headings []string
	for _, row := range model.rows() {
		if row.isHeader() {
			headings = append(headings, presentationOf(row.group).shortLabel)
		}
	}
	if want := []string{"blocked", "waiting"}; !reflect.DeepEqual(headings, want) {
		t.Fatalf("headings = %v, want %v (empty ready and draft groups hidden)", headings, want)
	}
}

func TestGroupedPullRequestsUseDisplayOrder(t *testing.T) {
	waiting := testPullRequest("PR_wait", "acme/api", 1)
	blocked := blockedPullRequest("PR_block", 2)
	draft := draftPullRequest("PR_draft", 3)
	ready := readyPullRequest("PR_ready", 4)
	model := groupedTestModel(waiting, blocked, draft, ready)

	var got []string
	for _, pullRequest := range model.groupedPullRequests() {
		got = append(got, pullRequest.ID)
	}
	want := []string{"PR_ready", "PR_block", "PR_wait", "PR_draft"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("grouped pull requests = %v, want %v", got, want)
	}
}

func TestCursorStartsOnTheFirstReadyPullRequestAndSkipsHeaders(t *testing.T) {
	model := groupedTestModel(
		blockedPullRequest("PR_block", 1),
		readyPullRequest("PR_ready", 2),
		draftPullRequest("PR_draft", 3),
	)

	steps := []struct {
		key  tea.Key
		want string
	}{
		{keyDown, "PR_block"},
		{keyDown, "PR_draft"},
		{keyDown, "PR_draft"},
		{keyUp, "PR_block"},
		{keyUp, "PR_ready"},
		{keyUp, "PR_ready"},
	}
	if got := cursorAt(model); got != "PR_ready" {
		t.Fatalf("initial cursor = %q, want PR_ready", got)
	}
	for _, step := range steps {
		model = press(t, model, step.key)
		if got := cursorAt(model); got != step.want {
			t.Fatalf("cursor = %q, want %q", got, step.want)
		}
	}
}

func TestRefreshKeepsCursorOnPullRequestThatMovedGroup(t *testing.T) {
	model := groupedTestModel(
		blockedPullRequest("PR_block", 1),
		testPullRequest("PR_move", "acme/api", 2),
	)
	model = selectPullRequest(t, model, "PR_move")

	moved := readyPullRequest("PR_move", 2)
	model = updateModel(t, model, refreshDoneMsg{result: app.RefreshResult{
		Snapshot: testSnapshot(blockedPullRequest("PR_block", 1), moved),
	}})
	if got := cursorAt(model); got != "PR_move" {
		t.Fatalf("cursor after the pull request moved to ready = %q, want PR_move", got)
	}
}

func TestFirstRefreshPlacesCursorOnTheFirstPullRequest(t *testing.T) {
	model := NewModel(
		context.Background(),
		app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
		nil,
		nil,
		testDependencies(),
	)
	model = updateModel(t, model, refreshDoneMsg{result: app.RefreshResult{
		Snapshot: testSnapshot(blockedPullRequest("PR_block", 2), readyPullRequest("PR_ready", 1)),
	}})
	if got := cursorAt(model); got != "PR_ready" {
		t.Fatalf("cursor = %q, want PR_ready, the first pull request on screen", got)
	}
}
