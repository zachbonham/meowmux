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
	bars     []color.Color // visualizer rows, bottom to top
	progress color.Color
	track    color.Color
}

func defaultStyles(dark bool) styles {
	pick := lipgloss.LightDark(dark)
	c := func(light, dark string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(dark))
	}
	accent := c("#8839EF", "#CBA6F7")
	muted := c("#6C6F85", "#7F849C")
	return styles{
		art:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(muted).Foreground(accent),
		title:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		artist:   lipgloss.NewStyle().Foreground(c("#4C4F69", "#CDD6F4")),
		text:     lipgloss.NewStyle().Foreground(c("#4C4F69", "#CDD6F4")),
		muted:    lipgloss.NewStyle().Foreground(muted),
		err:      lipgloss.NewStyle().Foreground(c("#D20F39", "#F38BA8")),
		selected: lipgloss.NewStyle().Bold(true).Background(accent).Foreground(c("#EFF1F5", "#1E1E2E")),
		helpKey:  lipgloss.NewStyle().Foreground(c("#4C4F69", "#A6ADC8")),
		bars:     lipgloss.Blend1D(barRows, accent, c("#EA76CB", "#F5C2E7")),
		progress: accent,
		track:    c("#BCC0CC", "#45475A"),
	}
}
