package tui_test

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/kenyounot123/prq/internal/tui"
	colorful "github.com/lucasb-eyer/go-colorful"
)

func colorHex(c color.Color) string {
	made, _ := colorful.MakeColor(c)
	return made.Hex()
}

func describeColors(t *testing.T, cells uv.ScreenBuffer, width, height int, light bool) string {
	t.Helper()
	names, colors := tui.ThemeTokens(light)
	tokens := make(map[string]string, len(names))
	var out strings.Builder
	for index, name := range names {
		tokens[colorHex(colors[index])] = name
		fmt.Fprintf(&out, "%-9s %s\n", name, colorHex(colors[index]))
	}
	token := func(c color.Color) string {
		name, ok := tokens[colorHex(c)]
		if !ok {
			t.Fatalf("color %s is not a theme token", colorHex(c))
		}
		return name
	}
	describe := func(cell *uv.Cell, previous string) string {
		var parts []string
		if strings.TrimSpace(cell.Content) == "" {
			_, fill, filled := strings.Cut(" "+previous, " on ")
			if filled && cell.Style.Bg != nil && token(cell.Style.Bg) == fill || !filled && cell.Style.Bg == nil {
				return previous
			}
		} else {
			if cell.Style.Fg != nil {
				parts = append(parts, token(cell.Style.Fg))
			}
			if cell.Style.Attrs&uv.AttrBold != 0 {
				parts = append(parts, "bold")
			}
		}
		if cell.Style.Bg != nil {
			parts = append(parts, "on "+token(cell.Style.Bg))
		}
		return strings.Join(parts, " ")
	}

	for y := range height {
		var text, runs strings.Builder
		previous := ""
		for x := range width {
			cell := cells.CellAt(x, y)
			text.WriteString(cell.Content)
			current := describe(cell, previous)
			if current != previous && current != "" {
				fmt.Fprintf(&runs, "  %d %s;", x, current)
			}
			previous = current
		}
		fmt.Fprintf(&out, "\n|%s\n", strings.TrimRight(text.String(), " "))
		if runs.Len() > 0 {
			fmt.Fprintf(&out, "    %s\n", runs.String())
		}
	}
	return out.String()
}

func TestColorsMatchGolden(t *testing.T) {
	const height = 24
	for _, name := range []string{"focus-ready", "focus-checked", "many-bottom", "none-ready", "loading", "stale", "error"} {
		for _, theme := range []struct {
			name, background string
			light            bool
		}{{"dark", "#0E1016", false}, {"light", "#FFFFFF", true}} {
			for _, width := range []int{80, 160} {
				if width == 160 && name != "focus-checked" {
					continue
				}
				file := fmt.Sprintf("%s-%d-%s.golden", name, width, theme.name)
				t.Run(file, func(t *testing.T) {
					model := onBackground(scenario(t, name).Model(width, height), theme.background)
					buffer := uv.NewScreenBuffer(width, height)
					uv.NewStyledString(model.View().Content).Draw(buffer, buffer.Bounds())
					got := describeColors(t, buffer, width, height, theme.light)

					path := filepath.Join("testdata", "color", file)
					if os.Getenv("UPDATE_GOLDEN") == "1" {
						if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					want, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if got != string(want) {
						t.Fatalf("colors differ from %s\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
					}
				})
			}
		}
	}
}

func TestRowStatesDifferWithoutColor(t *testing.T) {
	seen := map[string]string{}
	for state, name := range map[string]string{
		"plain": "focus-ready", "focused": "focus-blocked", "checked": "checked", "focused and checked": "focus-checked",
	} {
		cells := renderedCells(scenario(t, name).Model(120, screenHeight), 120)
		signature := ""
		for y := range screenHeight {
			text, marked := "", ""
			for x := range 120 {
				cell := cells.CellAt(x, y)
				text += cell.Content
				marked += fmt.Sprint(cell.Content, cell.Style.Attrs&uv.AttrBold != 0)
			}
			if strings.Contains(text, "api#201") {
				signature = marked
				break
			}
		}
		if other, ok := seen[signature]; ok || signature == "" {
			t.Errorf("%s row looks the same as %q without color", state, other)
		}
		seen[signature] = state
	}
}
