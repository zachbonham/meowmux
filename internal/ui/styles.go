package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// styles holds every color in the UI, so that a theme is one value of it.
type styles struct {
	art      lipgloss.Style
	title    lipgloss.Style
	artist   lipgloss.Style
	text     lipgloss.Style
	muted    lipgloss.Style
	err      lipgloss.Style
	selected lipgloss.Style
	helpKey  lipgloss.Style
	barsLow  color.Color // the visualizer's bottom row; it blends to barsHigh at the top
	barsHigh color.Color
	progress color.Color
	track    color.Color
}

// shade is one color for light backgrounds and one for dark.
type shade struct{ light, dark string }

// palette is a theme's colors, before they become styles.
type palette struct {
	title    shade // track title, and the search prompt
	artist   shade
	text     shade
	muted    shade // genres, credit, help descriptions
	border   shade // around the cover
	helpKey  shade
	accent   shade // selection background and the cover placeholder
	onAccent shade // text on the accent
	barsLow  shade // the visualizer blends from barsLow at the bottom to barsHigh at the top
	barsHigh shade
	progress shade
	track    shade // the unplayed part of the progress bar
	err      shade
}

// theme is a named palette.
type theme struct {
	Name string
	p    palette
}

// DefaultTheme is used when no theme is chosen.
const DefaultTheme = "charm"

// themes are in the order the theme key cycles through them.
var themes = []theme{
	// Charm's own colors: pink, purple and white, with a green accent.
	{"charm", palette{
		title:    shade{"#F25D94", "#FF60FF"},
		artist:   shade{"#201F26", "#FFFDF5"},
		text:     shade{"#201F26", "#F1EFEF"},
		muted:    shade{"#858392", "#858392"},
		border:   shade{"#7D56F4", "#6B50FF"},
		helpKey:  shade{"#04B575", "#00FFB2"},
		accent:   shade{"#7D56F4", "#6B50FF"},
		onAccent: shade{"#FFFDF5", "#FFFDF5"},
		barsLow:  shade{"#7D56F4", "#6B50FF"},
		barsHigh: shade{"#F25D94", "#FF60FF"},
		progress: shade{"#04B575", "#12C78F"},
		track:    shade{"#DFDBDD", "#3A3943"},
		err:      shade{"#E0601B", "#FF985A"},
	}},
	// Catppuccin Latte and Mocha, meowmux's first colors.
	{"catppuccin", palette{
		title:    shade{"#8839EF", "#CBA6F7"},
		artist:   shade{"#4C4F69", "#CDD6F4"},
		text:     shade{"#4C4F69", "#CDD6F4"},
		muted:    shade{"#6C6F85", "#7F849C"},
		border:   shade{"#6C6F85", "#7F849C"},
		helpKey:  shade{"#4C4F69", "#A6ADC8"},
		accent:   shade{"#8839EF", "#CBA6F7"},
		onAccent: shade{"#EFF1F5", "#1E1E2E"},
		barsLow:  shade{"#8839EF", "#CBA6F7"},
		barsHigh: shade{"#EA76CB", "#F5C2E7"},
		progress: shade{"#8839EF", "#CBA6F7"},
		track:    shade{"#BCC0CC", "#45475A"},
		err:      shade{"#D20F39", "#F38BA8"},
	}},
	// Dark and warm, like a record bar after hours: amber and rust on cream.
	{"ember", palette{
		title:    shade{"#A8461F", "#F2B256"},
		artist:   shade{"#3B2F2A", "#E8DCC8"},
		text:     shade{"#3B2F2A", "#E8DCC8"},
		muted:    shade{"#8A7768", "#8C7B6B"},
		border:   shade{"#B9A48F", "#5A4637"},
		helpKey:  shade{"#5E4B3C", "#C9B79C"},
		accent:   shade{"#A8461F", "#D9822B"},
		onAccent: shade{"#FBF4EA", "#1C1512"},
		barsLow:  shade{"#8C2F1B", "#B5462B"},
		barsHigh: shade{"#D9822B", "#F2B256"},
		progress: shade{"#C0622A", "#E0913A"},
		track:    shade{"#E2D6C6", "#3A2E27"},
		err:      shade{"#B3261E", "#E5675A"},
	}},
	// Heroku's dusty violet and lavender, as its site looked around 2012.
	{"heroku", palette{
		title:    shade{"#6762A6", "#C9C3E6"},
		artist:   shade{"#2E2A4A", "#F4F2FB"},
		text:     shade{"#2E2A4A", "#E4E0F2"},
		muted:    shade{"#77738F", "#8F8AAE"},
		border:   shade{"#9D97CC", "#6762A6"},
		helpKey:  shade{"#4F4A8C", "#AFA8DC"},
		accent:   shade{"#6762A6", "#6762A6"},
		onAccent: shade{"#FFFFFF", "#FFFFFF"},
		barsLow:  shade{"#4F4A8C", "#6762A6"},
		barsHigh: shade{"#9D97CC", "#C9C3E6"},
		progress: shade{"#6762A6", "#9D97CC"},
		track:    shade{"#DEDAEE", "#363250"},
		err:      shade{"#B8324A", "#F08A9B"},
	}},
}

// ThemeNames lists the themes, starting with the default.
func ThemeNames() []string {
	names := make([]string, len(themes))
	for i, t := range themes {
		names[i] = t.Name
	}
	return names
}

// themeIndex returns the position of a named theme, or -1.
func themeIndex(name string) int {
	for i, t := range themes {
		if t.Name == name {
			return i
		}
	}
	return -1
}

// HasTheme reports whether a theme by that name exists.
func HasTheme(name string) bool { return themeIndex(name) >= 0 }

func (p palette) styles(dark bool) styles {
	pick := lipgloss.LightDark(dark)
	c := func(s shade) color.Color { return pick(lipgloss.Color(s.light), lipgloss.Color(s.dark)) }
	return styles{
		art:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(c(p.border)).Foreground(c(p.accent)),
		title:    lipgloss.NewStyle().Bold(true).Foreground(c(p.title)),
		artist:   lipgloss.NewStyle().Foreground(c(p.artist)),
		text:     lipgloss.NewStyle().Foreground(c(p.text)),
		muted:    lipgloss.NewStyle().Foreground(c(p.muted)),
		err:      lipgloss.NewStyle().Foreground(c(p.err)),
		selected: lipgloss.NewStyle().Bold(true).Background(c(p.accent)).Foreground(c(p.onAccent)),
		helpKey:  lipgloss.NewStyle().Foreground(c(p.helpKey)),
		barsLow:  c(p.barsLow),
		barsHigh: c(p.barsHigh),
		progress: c(p.progress),
		track:    c(p.track),
	}
}
