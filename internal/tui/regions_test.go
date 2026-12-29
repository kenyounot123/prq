package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
)

func laneTestModel(ready, others int) Model {
	var pullRequests []app.PullRequest
	for number := 1; number <= ready; number++ {
		pullRequests = append(pullRequests, readyPullRequest(fmt.Sprintf("PR_ready_%d", number), number))
	}
	for number := 1; number <= others; number++ {
		id := fmt.Sprintf("PR_other_%d", number)
		switch number % 3 {
		case 0:
			pullRequests = append(pullRequests, blockedPullRequest(id, 100+number))
		case 1:
			pullRequests = append(pullRequests, testPullRequest(id, "acme/api", 100+number))
		default:
			pullRequests = append(pullRequests, draftPullRequest(id, 100+number))
		}
	}
	model := groupedTestModel(pullRequests...)
	model.refreshing = false
	return model
}

func assertFocusVisible(t *testing.T, model Model, where string) {
	t.Helper()
	lines := renderedLines(t, model)
	if len(lines) != model.height {
		t.Fatalf("%s: %d rows, want %d", where, len(lines), model.height)
	}
	marked := 0
	for _, line := range lines {
		if got := ansi.StringWidth(line); got != model.width {
			t.Fatalf("%s: width %d, want %d: %q", where, got, model.width, line)
		}
		if strings.HasPrefix(line, "▌") {
			marked++
			selected, _ := model.selectedPullRequest()
			if !strings.Contains(line, pullRequestLabel(selected)+" ") {
				t.Fatalf("%s: marker is on %q, want %s", where, line, pullRequestLabel(selected))
			}
		}
	}
	if marked != 1 {
		t.Fatalf("%s: %d focused rows on screen, want 1:\n%s", where, marked, strings.Join(lines, "\n"))
	}
}

func assertFocusInViewport(t *testing.T, model Model, where string) {
	t.Helper()
	layout := model.layout(model.rows(), model.bodyHeight())
	if !slices.Contains(layout.lane.visible(), model.selected) && !slices.Contains(layout.rest.visible(), model.selected) {
		t.Fatalf("%s: focused row %d is scrolled out of view", where, model.selected)
	}
}

func TestFocusedRowIsAlwaysVisible(t *testing.T) {
	for _, ready := range []int{0, 1, 4, 30} {
		for _, others := range []int{0, 2, 32} {
			if ready+others == 0 {
				continue
			}
			for height := 6; height <= 40; height++ {
				model := updateModel(t, laneTestModel(ready, others), tea.WindowSizeMsg{Width: 80, Height: height})
				total := ready + others
				for step := range 2 * total {
					where := fmt.Sprintf("ready=%d others=%d height=%d step=%d", ready, others, height, step)
					assertFocusInViewport(t, model, where)
					if step%7 == 0 || step == total-1 || step == total {
						assertFocusVisible(t, model, where)
					}
					key := keyDown
					if step >= total {
						key = keyUp
					}
					model = press(t, model, key)
				}
			}
		}
	}
}

func TestFocusStaysVisibleWhenTheTerminalIsResized(t *testing.T) {
	model := laneTestModel(30, 32)
	model.resize(80, 40)
	for range 45 {
		model = press(t, model, keyDown)
	}
	for _, height := range []int{40, 6, 13, 12, 40, 20, 7} {
		model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: height})
		assertFocusVisible(t, model, fmt.Sprintf("resized to %d", height))
	}
}

func TestHiddenCountsAccountForEveryPullRequest(t *testing.T) {
	for _, ready := range []int{0, 1, 4, 30} {
		for height := 6; height <= 40; height++ {
			model := updateModel(t, laneTestModel(ready, 32), tea.WindowSizeMsg{Width: 80, Height: height})
			for step := range ready + 32 {
				rows := model.rows()
				layout := model.layout(rows, model.bodyHeight())
				counted := 0
				for _, r := range []region{layout.lane, layout.rest} {
					above, below := r.hidden(rows)
					counted += above + below
					for _, line := range r.visible() {
						if isPullRequestLine(rows, line) {
							counted++
						}
					}
				}
				if counted != ready+32 {
					t.Fatalf("ready=%d height=%d step=%d: counted %d pull requests, want %d", ready, height, step, counted, ready+32)
				}
				model = press(t, model, keyDown)
			}
		}
	}
}

func TestReadyLaneStaysOnScreenWhileTheRestScrolls(t *testing.T) {
	model := updateModel(t, laneTestModel(4, 32), tea.WindowSizeMsg{Width: 80, Height: 24})
	for range 35 {
		model = press(t, model, keyDown)
	}
	rendered := strings.Join(renderedLines(t, model), "\n")
	for _, want := range []string{"● READY TO MERGE 4", "api#1 ", "api#4 ", "↑ 21 more"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("missing %q:\n%s", want, rendered)
		}
	}
}

func TestReadyLaneIsCappedAndSaysHowManyAreHidden(t *testing.T) {
	model := updateModel(t, laneTestModel(30, 32), tea.WindowSizeMsg{Width: 80, Height: 34})
	lines := renderedLines(t, model)
	rendered := strings.Join(lines, "\n")
	seam := lineContaining(rendered, "✗ BLOCKED")
	if body := model.bodyHeight(); seam < 0 || seam-headerRows > body/2+1 {
		t.Fatalf("seam is on row %d, so the lane takes more than half of %d rows:\n%s", seam, body, rendered)
	}
	if !strings.Contains(lines[seam-2], "↓ 17 more") {
		t.Fatalf("last lane row = %q, want the hidden ready count", lines[seam-2])
	}

	roomy := updateModel(t, laneTestModel(20, 2), tea.WindowSizeMsg{Width: 80, Height: 34})
	if rendered := strings.Join(renderedLines(t, roomy), "\n"); strings.Contains(rendered, "more") {
		t.Fatalf("the lane is capped although everything fits:\n%s", rendered)
	}
}

func TestReadyLaneSaysWhenNothingIsReady(t *testing.T) {
	model := updateModel(t, laneTestModel(0, 32), tea.WindowSizeMsg{Width: 80, Height: 34})
	for range 32 {
		model = press(t, model, keyDown)
	}
	lines := renderedLines(t, model)
	if !strings.Contains(lines[2], "● READY TO MERGE 0") || !strings.Contains(lines[3], "No pull requests ready to merge.") {
		t.Fatalf("lane = %q, %q", lines[2], lines[3])
	}
}

func TestShortTerminalFallsBackToOneList(t *testing.T) {
	model := updateModel(t, laneTestModel(4, 32), tea.WindowSizeMsg{Width: 80, Height: 12})
	for range 35 {
		model = press(t, model, keyDown)
	}
	rendered := strings.Join(renderedLines(t, model), "\n")
	if strings.Contains(rendered, "READY TO MERGE") || !strings.Contains(rendered, "more") {
		t.Fatalf("short terminal should scroll the lane away and count what is hidden:\n%s", rendered)
	}
}

func TestCrossingTheSeamStartsTheLowerRegionAtItsTop(t *testing.T) {
	model := updateModel(t, laneTestModel(30, 32), tea.WindowSizeMsg{Width: 80, Height: 34})
	for range 30 {
		model = press(t, model, keyDown)
	}
	selected, _ := model.selectedPullRequest()
	if app.StatusGroupOf(selected) != app.StatusBlocked || model.scroll.rest != 0 {
		t.Fatalf("after the last ready row: focus %s, lower offset %d", selected.ID, model.scroll.rest)
	}
	model = press(t, model, keyUp)
	if selected, _ = model.selectedPullRequest(); selected.ID != "PR_ready_30" {
		t.Fatalf("going back over the seam focused %s", selected.ID)
	}
}

func TestCountsWaitForData(t *testing.T) {
	for name, model := range map[string]Model{
		"loading": NewModel(t.Context(), app.Selection{}, nil, nil, testDependencies()),
		"failed":  updateModel(t, NewModel(t.Context(), app.Selection{}, nil, nil, testDependencies()), refreshDoneMsg{err: fmt.Errorf("offline")}),
	} {
		model.resize(160, 34)
		rendered := strings.Join(renderedLines(t, model), "\n")
		for _, forbidden := range []string{"0 open", "READY TO MERGE", "INSPECTOR", "space select", "c copy"} {
			if strings.Contains(rendered, forbidden) {
				t.Errorf("%s screen shows %q:\n%s", name, forbidden, rendered)
			}
		}
	}
}

func TestSeamCueSitsAtTheFarEndAndTheRuleMeansRowsAreHiddenAbove(t *testing.T) {
	for _, height := range []int{7, 10, 12, 24, 34} {
		model := updateModel(t, laneTestModel(4, 32), tea.WindowSizeMsg{Width: 80, Height: height})
		for step := range 36 {
			rows := model.rows()
			layout := model.layout(rows, model.bodyHeight())
			above, _ := layout.rest.hidden(rows)
			seam := renderedLines(t, model)[model.height-1-model.bodyHeight()]
			if layout.pinned {
				seam = renderedLines(t, model)[headerRows+layout.lane.viewport+2]
			}
			cue := fmt.Sprintf("↑ %d more", above)
			onReady := strings.Contains(seam, "READY TO MERGE")
			if ruled := strings.Contains(seam, "─"); !onReady && ruled != (above > 0) {
				t.Fatalf("height=%d step=%d: %d hidden above, seam %q", height, step, above, seam)
			}
			if above > 0 && layout.rest.moreRow && !strings.HasSuffix(strings.TrimRight(seam, " "), cue) {
				t.Fatalf("height=%d step=%d: seam %q does not end with %q", height, step, seam, cue)
			}
			model = press(t, model, keyDown)
		}
	}
}

func TestNoGroupHeadingIsLeftWithoutRows(t *testing.T) {
	for height := 6; height <= 40; height++ {
		model := updateModel(t, laneTestModel(4, 32), tea.WindowSizeMsg{Width: 80, Height: height})
		for step := range 36 {
			lines := renderedLines(t, model)
			for index, line := range lines[headerRows : len(lines)-1] {
				if !strings.Contains(line, "BLOCKED") && !strings.Contains(line, "WAITING ON") && !strings.Contains(line, "DRAFT") {
					continue
				}
				if next := lines[headerRows+index+1]; !strings.Contains(next, "□") {
					t.Fatalf("height=%d step=%d: heading %q has no rows:\n%s", height, step, line, strings.Join(lines, "\n"))
				}
			}
			model = press(t, model, keyDown)
		}
	}
}

func TestHelpKeyDoesNothingWithoutPullRequests(t *testing.T) {
	model := updateModel(t, groupedTestModel(), refreshDoneMsg{result: app.RefreshResult{Snapshot: testSnapshot()}})
	model.resize(120, 34)
	before := footerText(model)
	model = press(t, model, tea.Key{Text: "?", Code: '?'})
	if after := footerText(model); after != before || strings.TrimSpace(after) != "r refresh  q quit" {
		t.Fatalf("footer = %q then %q, want only r and q", before, after)
	}
}

func TestStaleLaneLosesItsBanner(t *testing.T) {
	model := laneTestModel(2, 3)
	model.resize(80, 34)
	fill := surface{fill: model.theme().ready}.blank(1)
	banner, _, _ := strings.Cut(fill, " ")
	if !strings.Contains(model.View().Content, banner) {
		t.Fatal("fresh lane has no banner")
	}
	model = updateModel(t, model, refreshDoneMsg{err: fmt.Errorf("offline")})
	if strings.Contains(model.View().Content, banner) {
		t.Fatal("stale lane still has the solid banner")
	}
}

func TestStaleNarrowTerminalKeepsEveryFooterKey(t *testing.T) {
	model := laneTestModel(2, 6)
	model.resize(80, 24)
	model = updateModel(t, model, refreshDoneMsg{err: errors.New("network unavailable")})
	footer := footerText(model)
	for _, key := range []string{"c copy url", "o open", "r refresh", "d details", "? help"} {
		if !strings.Contains(footer, key) {
			t.Errorf("footer = %q, missing %q", footer, key)
		}
	}
	if !strings.Contains(renderedLines(t, model)[1], "Refresh failed: network unavailable") {
		t.Error("the refresh failure is not under the header")
	}
}

func TestDetailsKeyDoesNothingWithoutPullRequests(t *testing.T) {
	model := NewModel(t.Context(), app.Selection{}, nil, nil, testDependencies())
	model.resize(80, 24)
	model = updateModel(t, model, tea.KeyPressMsg{Code: 'd', Text: "d"})
	model = updateModel(t, model, refreshDoneMsg{result: app.RefreshResult{Snapshot: testSnapshot(readyPullRequest("PR_1", 1))}})
	if model.detailPageVisible() {
		t.Fatal("d pressed while loading opened the detail page once data arrived")
	}
}

func TestRetryingAfterAFailedFirstLoadShowsLoading(t *testing.T) {
	model := NewModel(t.Context(), app.Selection{}, nil, nil, testDependencies())
	model.resize(80, 24)
	model = updateModel(t, model, refreshDoneMsg{err: errors.New("network unavailable")})
	model = updateModel(t, model, tea.KeyPressMsg{Code: 'r', Text: "r"})
	if text := strings.Join(renderedLines(t, model), "\n"); !strings.Contains(text, "Loading pull requests…") || strings.Contains(text, "Press r to retry") {
		t.Fatalf("retry still shows the old failure:\n%s", text)
	}
	model = updateModel(t, model, refreshDoneMsg{err: errors.New("still offline")})
	if text := strings.Join(renderedLines(t, model), "\n"); !strings.Contains(text, "Refresh failed: still offline") {
		t.Fatalf("a failed retry does not show its failure:\n%s", text)
	}
}
