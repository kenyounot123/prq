package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

func renderedLines(t *testing.T, model Model) []string {
	t.Helper()
	return strings.Split(ansi.Strip(model.View().Content), "\n")
}

func assertFitsTerminal(t *testing.T, model Model, label string) {
	t.Helper()
	lines := renderedLines(t, model)
	if len(lines) != model.height {
		t.Errorf("%s: render height = %d rows, want %d", label, len(lines), model.height)
	}
	for index, line := range lines {
		if got := ansi.StringWidth(line); got != model.width {
			t.Errorf("%s: line %d width = %d, want %d: %q", label, index+1, got, model.width, line)
		}
	}
}

func assertGolden(t *testing.T, name, raw string) {
	t.Helper()
	normalized := normalizeRender(raw)
	goldenPath := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(goldenPath, []byte(normalized), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if normalized != string(want) {
		t.Fatalf("render differs from %s\n--- got ---\n%s\n--- want ---\n%s", name, normalized, want)
	}
}

func TestRenderWideAndNarrowLayouts(t *testing.T) {
	tests := []struct {
		name       string
		width      int
		goldenFile string
		wide       bool
	}{
		{name: "wide", width: 157, goldenFile: "wide.golden", wide: true},
		{name: "wide 220", width: 220, goldenFile: "wide-220.golden", wide: true},
		{name: "wide full", width: 300, goldenFile: "wide-full.golden", wide: true},
		{name: "narrow", width: 80, goldenFile: "narrow.golden"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := renderTestModel()
			model.checked["PR_web_77"] = true
			model.checked["PR_api_184"] = true
			model = selectPullRequest(t, model, "PR_api_201")
			model = updateModel(t, model, tea.WindowSizeMsg{Width: tt.width, Height: 32})

			view := model.View()
			if !view.AltScreen {
				t.Fatal("View did not enable alternate screen")
			}
			if view.WindowTitle != "prq" {
				t.Fatalf("window title = %q, want prq", view.WindowTitle)
			}
			assertFitsTerminal(t, model, tt.name)

			stripped := ansi.Strip(view.Content)
			for _, required := range []string{
				"● 1 ready", "✗ 2 blocked", "○ 2 waiting", "◇ 1 draft",
				"2 picked", "synced 8m ago",
				"● READY TO MERGE", "✗ BLOCKED", "○ WAITING ON REVIEW", "◇ DRAFT",
				"api#201", "web#77", "Cache session lookups",
				"✓ approved", "✗ lint / PR Title", "changes requested",
				"◌ checks pending", "review required",
				"↑↓ move", "space select", "c copy 2 URLs", "esc clear", "? help",
			} {
				if !strings.Contains(stripped, required) {
					t.Errorf("render missing %q", required)
				}
			}
			if tt.wide {
				for _, required := range []string{
					"INSPECTOR", "selected PR", "✗ blocked",
					"1 of 22 failing", "○ required", "FAILING CHECKS", "d details",
				} {
					if !strings.Contains(stripped, required) {
						t.Errorf("wide render missing inspector content %q", required)
					}
				}
				if !strings.Contains(stripped, "6 open") {
					t.Error("wide header lost the open pull request count")
				}
			} else {
				for _, forbidden := range []string{"INSPECTOR", "selected PR", "1 of 22 failing"} {
					if strings.Contains(stripped, forbidden) {
						t.Errorf("narrow render unexpectedly contains inspector content %q", forbidden)
					}
				}
			}
			for _, forbidden := range []string{
				"WHY IT'S READY", "WHY IT'S BLOCKED", "WHAT IT NEEDS", "DESCRIPTION", "acme/api #190", "▸",
			} {
				if strings.Contains(stripped, forbidden) {
					t.Errorf("render still contains old detail-pane content %q", forbidden)
				}
			}

			blockedLine := renderedLines(t, model)[lineContaining(stripped, "✗ lint / PR Title")]
			blockedListPart := strings.SplitN(blockedLine, "│", 2)[0]
			if whyAt, titleAt := strings.Index(blockedListPart, "✗ lint / PR Title"), strings.Index(blockedListPart, "Rotate signing keys"); whyAt < 0 || titleAt < 0 || whyAt > titleAt {
				t.Errorf("why is not anchored before the title in %q", blockedListPart)
			}

			readyAt := strings.Index(stripped, "READY TO MERGE")
			blockedAt := strings.Index(stripped, "BLOCKED")
			waitingAt := strings.Index(stripped, "WAITING ON REVIEW")
			draftAt := strings.Index(stripped, "DRAFT")
			if !(readyAt >= 0 && readyAt < blockedAt && blockedAt < waitingAt && waitingAt < draftAt) {
				t.Errorf("group order is not ready, blocked, waiting, draft (positions %d, %d, %d, %d)", readyAt, blockedAt, waitingAt, draftAt)
			}
			assertGolden(t, tt.goldenFile, view.Content)
		})
	}
}

func TestRenderExpandsWorkspaceToTerminalWidth(t *testing.T) {
	model := renderTestModel()
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 300, Height: 32})
	assertFitsTerminal(t, model, "300-column terminal")

	lines := renderedLines(t, model)
	left := len(lines[0]) - len(strings.TrimLeft(lines[0], " "))
	if left != pageMargin {
		t.Fatalf("left margin = %d, want %d for a full-width workspace", left, pageMargin)
	}
	wantContentWidth := 300 - 2*pageMargin
	if got := model.contentWidth(); got != wantContentWidth {
		t.Fatalf("content width = %d, want %d", got, wantContentWidth)
	}
	wantListWidth := wantContentWidth - inspectorGap - inspectorWidth
	if got := model.listWidth(); got != wantListWidth {
		t.Fatalf("list width = %d, want %d beside the inspector", got, wantListWidth)
	}

	inspectorAt := strings.Index(lines[2], "╭")
	if inspectorAt < 0 || ansi.StringWidth(lines[2][:inspectorAt]) != pageMargin+wantListWidth+inspectorGap {
		t.Fatalf("inspector does not sit against the right page margin at column %d: %q", inspectorAt, lines[2])
	}
	if !strings.Contains(lines[0], "prq") || !strings.Contains(strings.Join(lines, "\n"), "INSPECTOR") {
		t.Fatalf("wide workspace does not contain the list and inspector: %q", lines[0])
	}
	if width := ansi.StringWidth(strings.TrimRight(lines[0], " ")) - left; width != wantContentWidth {
		t.Fatalf("workspace line width = %d, want %d", width, wantContentWidth)
	}
}

func TestRenderDetailsKeyTogglesTheInspector(t *testing.T) {
	model := renderTestModel()
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 157, Height: 32})
	if !strings.Contains(ansi.Strip(model.View().Content), "INSPECTOR") {
		t.Fatal("wide terminal is missing its inspector by default")
	}
	if !strings.Contains(ansi.Strip(model.View().Content), "the card follows the highlight") {
		t.Fatal("wide terminal is missing the inspector hint")
	}

	model = updateModel(t, model, tea.KeyPressMsg(tea.Key{Text: "d", Code: 'd'}))
	if strings.Contains(ansi.Strip(model.View().Content), "INSPECTOR") {
		t.Fatal("d did not hide the inspector")
	}
	model = updateModel(t, model, tea.KeyPressMsg(tea.Key{Text: "d", Code: 'd'}))
	if !strings.Contains(ansi.Strip(model.View().Content), "INSPECTOR") {
		t.Fatal("d did not show the inspector again")
	}

	model = renderTestModel()
	model = selectPullRequest(t, model, "PR_api_201")
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 32})
	if strings.Contains(ansi.Strip(model.View().Content), "INSPECTOR") {
		t.Fatal("narrow terminal should not show the rail by default")
	}
	model = updateModel(t, model, tea.KeyPressMsg(tea.Key{Text: "d", Code: 'd'}))
	narrow := ansi.Strip(model.View().Content)
	if !strings.Contains(narrow, "INSPECTOR") || !strings.Contains(narrow, "1 of 22 failing") {
		t.Fatalf("d on a narrow terminal did not show the detail page:\n%s", narrow)
	}
	if strings.Contains(narrow, "● READY TO MERGE") {
		t.Fatal("narrow detail page should replace the list, not squeeze it")
	}
	model = updateModel(t, model, tea.KeyPressMsg(tea.Key{Text: "d", Code: 'd'}))
	if !strings.Contains(ansi.Strip(model.View().Content), "● READY TO MERGE") {
		t.Fatal("d did not return from the narrow detail page to the list")
	}
}

func TestRenderFitsTerminalAtEverySize(t *testing.T) {
	for _, width := range []int{12, 20, 30, 60, 80, 99, 100, 120, 180, 300} {
		for _, height := range []int{6, 8, 12, 20, 40} {
			for _, help := range []bool{false, true} {
				for _, checked := range []int{0, 1, 4} {
					model := renderTestModel()
					model.showHelp = help
					model.status = statusLine{text: "Copied 3 PRs.", kind: statusSuccess}
					for _, pullRequest := range model.pullRequests[:checked] {
						model.checked[pullRequest.ID] = true
					}
					model.resize(width, height)
					rendered := ansi.Strip(model.View().Content)
					for index, line := range strings.Split(rendered, "\n") {
						if got := ansi.StringWidth(line); got != width {
							t.Fatalf("%dx%d help=%v checked=%d: line %d width = %d: %q", width, height, help, checked, index+1, got, line)
						}
					}
					if got := strings.Count(rendered, "\n") + 1; got != height {
						t.Fatalf("%dx%d help=%v checked=%d: rendered %d rows, want %d", width, height, help, checked, got, height)
					}
				}
			}
		}
	}
}

func TestRenderBeforeFirstWindowSizeDoesNotPanic(t *testing.T) {
	_ = renderTestModel().View()
}

func TestRenderListAnchorsReasonBesideTheLabel(t *testing.T) {
	model := renderTestModel()
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 157, Height: 32})
	rendered := ansi.Strip(model.View().Content)

	for _, want := range []string{
		"✓ approved", "◌ checks pending", "review required",
		"✗ lint / PR Title", "changes requested",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("render missing %q", want)
		}
	}
	if strings.Contains(rendered, "✗ lint / PR Title failing") {
		t.Error("blocked detail is still rendered as a second line")
	}

	readyLine := renderedLines(t, model)[lineContaining(rendered, "api#184")]
	labelAt := strings.Index(readyLine, "api#184")
	whyAt := strings.Index(readyLine, "✓ approved")
	titleAt := strings.Index(readyLine, "Fix session refresh")
	ageAt := strings.Index(readyLine, "10d")
	if labelAt < 0 || whyAt < 0 || titleAt < 0 || ageAt < 0 || !(labelAt < whyAt && whyAt < titleAt && titleAt < ageAt) {
		t.Errorf("row order = %q, want label, why, title, age", readyLine)
	}
	if strings.Contains(rendered, "acme/api#201") {
		t.Error("list label includes the owner")
	}
}

func TestRenderReadyReasonDistinguishesApprovalFromNoReviewNeeded(t *testing.T) {
	approved := readyPullRequest("PR_approved", 1)
	noReview := testPullRequest("PR_no_review", "acme/api", 2)
	noReview.Review, noReview.Checks = app.ReviewNone, app.ChecksPassing
	model := groupedTestModel(noReview, approved)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 120, Height: 20})

	rendered := ansi.Strip(model.View().Content)
	if !strings.Contains(rendered, "no review needed") || !strings.Contains(rendered, "✓ approved") {
		t.Fatalf("ready rows do not distinguish the two reasons:\n%s", rendered)
	}
	noReviewLine := renderedLines(t, model)[lineContaining(rendered, "api#2")]
	if !strings.Contains(noReviewLine, "no review needed") {
		t.Errorf("no-review row = %q", noReviewLine)
	}
}

func TestRenderBlockedReasonsAndInspectorShowTheFailingCheck(t *testing.T) {
	model := renderTestModel()
	model = selectPullRequest(t, model, "PR_api_201")
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 157, Height: 32})
	rendered := ansi.Strip(model.View().Content)

	for _, want := range []string{
		"✗ lint / PR Title", "FAILING CHECKS", "1 of 22 failing", "○ required",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("render missing %q", want)
		}
	}
	if strings.Contains(rendered, "✗ lint / PR Title failing") {
		t.Error("blocked detail is duplicated under the row")
	}
	webLine := renderedLines(t, model)[lineContaining(rendered, "web#77")]
	if !strings.Contains(webLine, "changes requested") {
		t.Fatalf("changes-requested row = %q", webLine)
	}

	noNames := blockedPullRequest("PR_no_names", 3)
	noNames.FailingChecks = nil
	noNames.ChecksTotal = 0
	model = groupedTestModel(noNames)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 120, Height: 16})
	if rendered := ansi.Strip(model.View().Content); !strings.Contains(rendered, "✗ checks failing") {
		t.Fatalf("blocked row without check names lost its fallback:\n%s", rendered)
	}
}

func TestRenderSyncStates(t *testing.T) {
	tests := []struct {
		name  string
		model func() Model
		want  string
	}{
		{"synced", renderTestModel, "synced 8m ago"},
		{"refreshing with data", func() Model {
			model := renderTestModel()
			model.refreshing = true
			return model
		}, "refreshing · synced 8m ago"},
		{"stale", func() Model {
			return updateModel(t, renderTestModel(), refreshDoneMsg{err: errors.New("offline")})
		}, "stale · synced 8m ago"},
		{"first sync", func() Model {
			return NewModel(context.Background(), app.Selection{}, nil, nil, testDependencies())
		}, "syncing…"},
		{"first sync failed", func() Model {
			model := NewModel(context.Background(), app.Selection{}, nil, nil, testDependencies())
			return updateModel(t, model, refreshDoneMsg{err: errors.New("offline")})
		}, "never synced"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := updateModel(t, tt.model(), tea.WindowSizeMsg{Width: 120, Height: 32})
			header := renderedLines(t, model)[0]
			if !strings.HasSuffix(strings.TrimRight(header, " "), tt.want) {
				t.Fatalf("header = %q, want it to end with %q", header, tt.want)
			}
		})
	}
}

func TestRenderRefreshAndHelpStates(t *testing.T) {
	helpBindings := []string{
		"↑↓ move", "space select", "a select all", "esc clear", "c copy url",
		"C copy all URLs", "o open", "r refresh", "d details", "? less", "q quit",
	}
	tests := []struct {
		name       string
		goldenFile string
		width      int
		model      func() Model
		required   []string
	}{
		{
			name:       "stale cached data",
			goldenFile: "stale.golden",
			width:      120,
			model: func() Model {
				return updateModel(t, renderTestModel(), refreshDoneMsg{err: errors.New("network unavailable")})
			},
			required: []string{"stale · synced 8m ago", "api#184", "Refresh failed: network unavailable"},
		},
		{
			name:       "first refresh failure",
			goldenFile: "refresh-error.golden",
			width:      120,
			model: func() Model {
				model := NewModel(
					context.Background(),
					app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
					nil,
					nil,
					testDependencies(),
				)
				return updateModel(t, model, refreshDoneMsg{err: errors.New("network unavailable")})
			},
			required: []string{"never synced", "Refresh failed: network unavailable", "Press r to retry or q to quit."},
		},
		{
			name:       "loading",
			goldenFile: "loading.golden",
			width:      120,
			model: func() Model {
				return NewModel(
					context.Background(),
					app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
					nil,
					nil,
					testDependencies(),
				)
			},
			required: []string{"syncing…", "Loading pull requests…"},
		},
		{
			name:       "empty",
			goldenFile: "empty.golden",
			width:      120,
			model: func() Model {
				model := NewModel(
					context.Background(),
					app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
					snapshotPointer(testSnapshot()),
					nil,
					testDependencies(),
				)
				return updateModel(t, model, refreshDoneMsg{result: app.RefreshResult{Snapshot: testSnapshot()}})
			},
			required: []string{"No open pull requests."},
		},
		{
			name:       "expanded help",
			goldenFile: "help.golden",
			width:      120,
			model: func() Model {
				return updateModel(t, renderTestModel(), tea.KeyPressMsg(tea.Key{Text: "?", Code: '?'}))
			},
			required: append([]string{"? less"}, helpBindings...),
		},
		{
			name:       "expanded help narrow",
			goldenFile: "help-narrow.golden",
			width:      60,
			model: func() Model {
				return updateModel(t, renderTestModel(), tea.KeyPressMsg(tea.Key{Text: "?", Code: '?'}))
			},
			required: append([]string{"? less"}, helpBindings...),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := updateModel(t, tt.model(), tea.WindowSizeMsg{Width: tt.width, Height: 32})
			raw := model.View().Content
			stripped := ansi.Strip(raw)
			for _, required := range tt.required {
				if !strings.Contains(stripped, required) {
					t.Errorf("render missing %q", required)
				}
			}
			assertFitsTerminal(t, model, tt.name)
			assertGolden(t, tt.goldenFile, raw)
		})
	}
}

func TestRenderSelectionShowsInHeaderAndFooterWithoutStealingARow(t *testing.T) {
	model := updateModel(t, renderTestModel(), tea.WindowSizeMsg{Width: 120, Height: 32})
	header := renderedLines(t, model)[0]
	if strings.Contains(header, "picked") {
		t.Fatal("header claims a selection when nothing is checked")
	}
	without := model.bodyHeight()
	model.checked["PR_api_184"] = true
	model.checked["PR_api_201"] = true
	if with := model.bodyHeight(); with != without {
		t.Fatalf("body height with selection = %d, want %d", with, without)
	}

	lines := renderedLines(t, model)
	if !strings.Contains(lines[0], "2 picked") {
		t.Fatalf("header = %q, want the picked count", lines[0])
	}
	footer := lines[len(lines)-1]
	for _, want := range []string{"c copy 2 URLs", "esc clear", "selection survives refresh"} {
		if !strings.Contains(footer, want) {
			t.Fatalf("footer = %q, want %q", footer, want)
		}
	}
	rendered := strings.Join(lines, "\n")
	if strings.Contains(rendered, "api#201 api#184") {
		t.Fatal("selection tray is still rendered")
	}
	assertFitsTerminal(t, model, "selection")
}

func TestRenderListScrollsToKeepCursorVisible(t *testing.T) {
	var pullRequests []app.PullRequest
	for number := 1; number <= 30; number++ {
		pullRequests = append(pullRequests, testPullRequest(fmt.Sprintf("PR_%02d", number), "acme/api", number))
	}
	model := groupedTestModel(pullRequests...)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 120, Height: 16})

	for range 20 {
		model = press(t, model, keyDown)
	}
	rendered := ansi.Strip(model.View().Content)
	if !strings.Contains(rendered, "api#21 ") {
		t.Fatalf("cursor row api#21 is not visible:\n%s", rendered)
	}
	if strings.Contains(rendered, "api#1 ") {
		t.Fatalf("list did not scroll:\n%s", rendered)
	}

	for range 19 {
		model = press(t, model, keyUp)
	}
	model = press(t, model, keyUp)
	rendered = ansi.Strip(model.View().Content)
	if !strings.Contains(rendered, "WAITING ON REVIEW") || !strings.Contains(rendered, "api#1 ") {
		t.Fatalf("scrolling back up lost the group header or cursor row:\n%s", rendered)
	}
}

func TestRenderCursorRowHasPurpleBackground(t *testing.T) {
	model := updateModel(t, renderTestModel(), tea.WindowSizeMsg{Width: 120, Height: 32})
	raw := model.View().Content
	if !strings.Contains(raw, "48;2;169;146;255") {
		t.Fatal("cursor row has no #A992FF background")
	}
}

func TestRenderSanitizesUntrustedPullRequestTextWithoutMutatingDomainData(t *testing.T) {
	pullRequest := app.PullRequest{
		ID:            "PR_hostile",
		Repository:    "acme/\x1b[31mapi\x1b[0m",
		Number:        9,
		Title:         "Fix \x1b]8;;https://evil.example\x1b\\linked\x1b]8;;\x1b\\ title\rback\bspace\u0085c1",
		Body:          "First \x1b]52;c;c2VjcmV0\x07line\r\nSecond\b line\u0085end",
		Branch:        "feature/\x1b[2Jbranch",
		URL:           "https://github.com/acme/api/pull/9\x1b[2J",
		CreatedAt:     time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC),
		Review:        app.ReviewApproved,
		Checks:        app.ChecksFailing,
		FailingChecks: []string{"lint \x1b[2J/ PR Title", "lint \x1b[2J/ PR Title"},
		ChecksTotal:   2,
	}
	original := pullRequest
	original.FailingChecks = append([]string(nil), pullRequest.FailingChecks...)
	model := groupedTestModel(pullRequest)
	model.checked[pullRequest.ID] = true
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 180, Height: 32})

	raw := model.View().Content
	stripped := ansi.Strip(raw)
	for _, want := range []string{
		"api#9",
		"Fix linked title�back�space�c1",
		"✗ lint / PR Title",
		"1 of 2 failing",
	} {
		if !strings.Contains(stripped, want) {
			t.Errorf("sanitized render missing %q:\n%s", want, stripped)
		}
	}
	for _, forbidden := range []string{"https://evil.example", "c2VjcmV0", "c3RhdHVz", "\x1b[31m", "\x1b[2J", "\r", "\b", "\u0085"} {
		if strings.Contains(stripped, forbidden) {
			t.Errorf("sanitized render contains %q:\n%s", forbidden, stripped)
		}
	}
	for _, forbidden := range []string{"\x1b[2J", "\x1b]8;", "\x1b]52;"} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("raw render contains untrusted terminal sequence %q", forbidden)
		}
	}
	if !reflect.DeepEqual(model.pullRequests[0], original) {
		t.Fatalf("render mutated domain pull request = %#v, want %#v", model.pullRequests[0], original)
	}
}

func TestRenderSanitizesUntrustedErrorsAndStatusText(t *testing.T) {
	hostile := errors.New("network \x1b[2Jfailed\x1b]52;c;c2VjcmV0\x07\rnow\b\u0085")

	t.Run("first refresh error", func(t *testing.T) {
		model := NewModel(
			context.Background(),
			app.Selection{Organization: "acme", Repositories: []string{"acme/api"}},
			nil,
			nil,
			testDependencies(),
		)
		model = updateModel(t, model, refreshDoneMsg{err: hostile})
		model = updateModel(t, model, tea.WindowSizeMsg{Width: 120, Height: 32})

		stripped := ansi.Strip(model.View().Content)
		if !strings.Contains(stripped, "Refresh failed: network failed�now��") {
			t.Fatalf("sanitized refresh error missing from render:\n%s", stripped)
		}
		if strings.Contains(stripped, "c2VjcmV0") || strings.Contains(stripped, "\r") || strings.Contains(stripped, "\b") {
			t.Fatalf("refresh error retained unsafe content:\n%s", stripped)
		}
	})

	t.Run("action status", func(t *testing.T) {
		model := renderTestModel()
		model = updateModel(t, model, actionDoneMsg{
			generation: model.generation,
			action:     "Copy",
			err:        hostile,
		})
		model = updateModel(t, model, tea.WindowSizeMsg{Width: 120, Height: 32})

		stripped := ansi.Strip(model.View().Content)
		if !strings.Contains(stripped, "Copy failed: network failed�now��") {
			t.Fatalf("sanitized action status missing from render:\n%s", stripped)
		}
		if strings.Contains(stripped, "c2VjcmV0") || strings.Contains(stripped, "\r") || strings.Contains(stripped, "\b") {
			t.Fatalf("action status retained unsafe content:\n%s", stripped)
		}
	})
}

func TestRenderFooterKeepsStatusVisibleAtNarrowWidth(t *testing.T) {
	model := renderTestModel()
	model.status = statusLine{text: "Copied pull request URL.", kind: statusSuccess}
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 60, Height: 24})
	lines := renderedLines(t, model)
	footer := lines[len(lines)-1]
	if !strings.Contains(footer, "✓ Copied pull request URL.") || !strings.Contains(footer, "? help") {
		t.Fatalf("footer = %q, want the status and the help key both kept", footer)
	}
}

func TestCompactAge(t *testing.T) {
	now := time.Date(2026, 7, 30, 16, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		then time.Time
		want string
	}{
		"seconds":      {now.Add(-30 * time.Second), "now"},
		"minutes":      {now.Add(-11 * time.Minute), "11m"},
		"hours":        {now.Add(-2 * time.Hour), "2h"},
		"days":         {now.Add(-49 * time.Hour), "2d"},
		"future":       {now.Add(time.Hour), "now"},
		"zero instant": {time.Time{}, "now"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := compactAge(now, tt.then); got != tt.want {
				t.Fatalf("compactAge() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderDetailPageFitsNarrowWidths(t *testing.T) {
	for width := 12; width < inspectorMinContentWidth+2; width++ {
		model := renderTestModel()
		model.details = detailsShown
		model.resize(width, 24)
		assertFitsTerminal(t, model, fmt.Sprintf("detail page width %d", width))
	}
}
