package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	colorful "github.com/lucasb-eyer/go-colorful"
)

type theme struct {
	text, secondary, muted           color.Color
	accent                           color.Color
	ready, blocked, waiting, onReady color.Color
	focusFill, panelFill             color.Color
	readyFill                        color.Color
	rule                             color.Color
}

func oklch(lightness, chroma, hue float64) color.Color {
	return lipgloss.Color(colorful.OkLch(lightness, chroma, hue).Clamped().Hex())
}

var darkTheme = theme{
	text:      oklch(0.94, 0.008, 270),
	secondary: oklch(0.79, 0.025, 267),
	muted:     oklch(0.70, 0.030, 266),

	accent: lipgloss.Color("#A992FF"),

	ready:   oklch(0.88, 0.140, 153),
	waiting: oklch(0.80, 0.120, 77),
	blocked: oklch(0.72, 0.150, 12),
	onReady: oklch(0.22, 0.040, 155),

	focusFill: oklch(0.33, 0.060, 292),
	panelFill: oklch(0.24, 0.022, 268),
	readyFill: oklch(0.27, 0.040, 160),
	rule:      oklch(0.46, 0.030, 270),
}

var lightTheme = theme{
	text:      oklch(0.24, 0.020, 270),
	secondary: oklch(0.43, 0.025, 267),
	muted:     oklch(0.50, 0.030, 266),

	accent: oklch(0.45, 0.210, 292),

	ready:   oklch(0.48, 0.120, 150),
	waiting: oklch(0.42, 0.085, 70),
	blocked: oklch(0.36, 0.140, 15),
	onReady: oklch(0.99, 0.010, 150),

	focusFill: oklch(0.93, 0.030, 292),
	panelFill: oklch(0.955, 0.008, 268),
	readyFill: oklch(0.94, 0.045, 155),
	rule:      oklch(0.72, 0.020, 270),
}

func (m Model) theme() theme {
	if m.lightBackground {
		return lightTheme
	}
	return darkTheme
}

// Styled text ends with a reset, so a fill has to be part of every span;
// wrapping a finished line leaves holes in it.
type surface struct{ fill color.Color }

func (s surface) ink(c color.Color) lipgloss.Style {
	style := lipgloss.NewStyle().Foreground(c)
	if s.fill != nil {
		style = style.Background(s.fill)
	}
	return style
}

func (s surface) bold(c color.Color) lipgloss.Style { return s.ink(c).Bold(true) }

func (s surface) blank(width int) string {
	style := lipgloss.NewStyle()
	if s.fill != nil {
		style = style.Background(s.fill)
	}
	return style.Render(spaces(width))
}
