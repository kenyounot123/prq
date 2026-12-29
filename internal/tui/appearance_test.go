package tui_test

import (
	"image/color"
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/kenyounot123/prq/internal/app"
	"github.com/kenyounot123/prq/internal/demo"
	"github.com/kenyounot123/prq/internal/tui"
	colorful "github.com/lucasb-eyer/go-colorful"
)

const screenHeight = 34

func scenario(t *testing.T, name string) demo.Scenario {
	t.Helper()
	for _, candidate := range demo.Scenarios() {
		if candidate.Name == name {
			return candidate
		}
	}
	t.Fatalf("no scenario %q", name)
	return demo.Scenario{}
}

func renderedCells(model tui.Model, width int) uv.ScreenBuffer {
	buffer := uv.NewScreenBuffer(width, screenHeight)
	uv.NewStyledString(model.View().Content).Draw(buffer, buffer.Bounds())
	return buffer
}

func onBackground(model tui.Model, hex string) tui.Model {
	background, _ := colorful.Hex(hex)
	return demo.Send(model, tea.BackgroundColorMsg{Color: background})
}

func luminance(c color.Color) float64 {
	made, _ := colorful.MakeColor(c)
	r, g, b := made.LinearRgb()
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func contrast(a, b color.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

func rowOf(t *testing.T, model tui.Model, needle string) int {
	t.Helper()
	for y, line := range strings.Split(ansi.Strip(model.View().Content), "\n") {
		if strings.Contains(line, needle) {
			return y
		}
	}
	t.Fatalf("%q is not on screen:\n%s", needle, ansi.Strip(model.View().Content))
	return 0
}

func assertUnbrokenFill(t *testing.T, cells uv.ScreenBuffer, y, from, to int) {
	t.Helper()
	for x := from; x <= to; x++ {
		want, got := cells.CellAt(to, y).Style.Bg, cells.CellAt(x, y).Style.Bg
		if want == nil || got == nil || contrast(want, got) != 1 {
			t.Fatalf("row %d: fill at column %d is %v, want %v", y, x, got, want)
		}
	}
}

func TestReadyLaneIsFilledFromEdgeToEdge(t *testing.T) {
	for _, width := range []int{80, 120, 160} {
		model := scenario(t, "focus-blocked").Model(width, screenHeight)
		cells, right := renderedCells(model, width), width-1
		if width == 160 {
			right = width - 1 - 1 - 37 - 1
		}
		for _, label := range []string{"api#184", "web#103", "api#177"} {
			assertUnbrokenFill(t, cells, rowOf(t, model, label), 0, right)
		}
		if cells.CellAt(0, rowOf(t, model, "web#96")).Style.Bg != nil {
			t.Fatal("a blocked row carries the lane fill")
		}
	}
}

func TestFocusedRowHasAnAccentBarAndAnUnbrokenTint(t *testing.T) {
	for name, label := range map[string]string{"focus-ready": "api#184", "focus-blocked": "api#201"} {
		model := scenario(t, name).Model(120, screenHeight)
		cells, y := renderedCells(model, 120), rowOf(t, model, label)
		assertUnbrokenFill(t, cells, y, 0, 119)
		bar := cells.CellAt(0, y)
		if bar.Content != "▌" || contrast(bar.Style.Fg, bar.Style.Bg) < 3 {
			t.Fatalf("%s: focus bar is %q with contrast %.2f", name, bar.Content, contrast(bar.Style.Fg, bar.Style.Bg))
		}
	}
}

func TestTextIsReadableOnLightAndDarkTerminals(t *testing.T) {
	backgrounds := []string{
		"#000000", "#0E1016", "#1E1E1E", "#282C34", "#002B36",
		"#FFFFFF", "#FAFAFA", "#EFF1F5", "#FDF6E3",
	}
	const nonTextGlyphs = "─│╭╮╰╯▌"
	for _, background := range backgrounds {
		t.Run(background, func(t *testing.T) {
			page, _ := colorful.Hex(background)
			for _, state := range demo.Scenarios() {
				cells := renderedCells(onBackground(state.Model(160, screenHeight), background), 160)
				for y := range screenHeight {
					for x := range 160 {
						cell := cells.CellAt(x, y)
						if strings.TrimSpace(cell.Content) == "" || strings.Contains(nonTextGlyphs, cell.Content) {
							continue
						}
						var behind color.Color = page
						if cell.Style.Bg != nil {
							behind = cell.Style.Bg
						}
						if cell.Style.Fg == nil {
							t.Fatalf("%s: %q at %d,%d has no color of its own", state.Name, cell.Content, x, y)
						}
						if got := contrast(cell.Style.Fg, behind); got < 4.5 {
							t.Fatalf("%s: %q at %d,%d has contrast %.2f, want at least 4.5", state.Name, cell.Content, x, y, got)
						}
					}
				}
			}
		})
	}
}

func TestInspectorMarksEachFailingCheckOnce(t *testing.T) {
	model := scenario(t, "long-checks").Model(160, screenHeight)
	var card []string
	for _, line := range strings.Split(ansi.Strip(model.View().Content), "\n") {
		if parts := strings.Split(line, "│"); len(parts) == 3 {
			card = append(card, strings.TrimRight(parts[1], " "))
		}
	}
	text := strings.Join(card, "\n")
	_, failing, _ := strings.Cut(text, "FAILING CHECKS")
	if got := strings.Count(failing, "✗"); got != 3 {
		t.Errorf("three failing checks have %d marks:\n%s", got, failing)
	}
	unwrapped := strings.Join(strings.Fields(failing), "")
	for _, name := range []string{
		"integration / postgres-16 / ubuntu-latest / shard 3 of 8 (billing-and-invoicing)",
		"e2e_checkout_with_saved_payment_method_and_expired_card_retry",
		"deploy-preview",
	} {
		if !strings.Contains(unwrapped, strings.Join(strings.Fields(name), "")) {
			t.Errorf("card lost part of %q:\n%s", name, failing)
		}
	}
}

func TestInspectorCountsChecksThatDoNotFit(t *testing.T) {
	model := scenario(t, "long-checks").Model(160, 22)
	rendered := ansi.Strip(model.View().Content)
	if !strings.Contains(rendered, "more") || !strings.Contains(rendered, "╰") {
		t.Fatalf("a short terminal should count hidden checks and close the card:\n%s", rendered)
	}
}

func TestInspectorNeverHidesFailingChecksSilently(t *testing.T) {
	for height := 17; height <= screenHeight; height++ {
		rendered := ansi.Strip(scenario(t, "long-checks").Model(160, height).View().Content)
		_, failing, found := strings.Cut(rendered, "FAILING CHECKS")
		if !found {
			t.Fatalf("height %d: no failing checks section:\n%s", height, rendered)
		}
		if !strings.Contains(failing, "deploy-preview") && !strings.Contains(failing, " more") && !strings.Contains(failing, "3 failing") {
			t.Errorf("height %d: checks are hidden without a count:\n%s", height, failing)
		}
	}
}

func TestCountsOfOneAreSingular(t *testing.T) {
	model := scenario(t, "checked-one").Model(120, screenHeight)
	rendered := ansi.Strip(model.View().Content)
	if !strings.Contains(rendered, "copy 1 URL ") {
		t.Fatalf("footer does not say \"copy 1 URL\":\n%s", rendered)
	}

	single := demo.Scenario{Pulls: demo.PullRequests()[:1], Cached: true}.Model(120, screenHeight)
	next, cmd := single.Update(tea.KeyPressMsg{Code: 'C', Text: "C"})
	next, _ = next.Update(cmd())
	if rendered := ansi.Strip(next.View().Content); !strings.Contains(rendered, "Copied 1 pull request.") {
		t.Fatalf("copying one pull request is not singular:\n%s", rendered)
	}
}

func TestDashboardAsksForTheTerminalBackground(t *testing.T) {
	model := tui.NewModel(t.Context(), app.Selection{}, nil, nil, tui.Dependencies{})
	next, cmd := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd == nil {
		t.Fatal("the first window size did not ask for the background color")
	}
	if _, cmd = next.Update(tea.WindowSizeMsg{Width: 90, Height: 24}); cmd != nil {
		t.Fatal("every resize asks for the background color again")
	}
	if _, cmd = next.Update(tea.FocusMsg{}); cmd == nil {
		t.Fatal("returning to the terminal did not ask for the background color")
	}
}
