package ui

import "github.com/charmbracelet/lipgloss"

var (
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF6B35")).
		MarginBottom(1)

	Subtitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	Success = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#2ECC71"))

	Warning = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F39C12"))

	Error = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E74C3C"))

	Muted = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888"))

	Accent = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#3498DB"))

	Bold = lipgloss.NewStyle().Bold(true)

	Card = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#444444")).
		Padding(0, 1).
		MarginBottom(1)

	ProgressBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B35"))

	ProgressEmpty = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#333333"))
)

func RenderBar(pct float64, width int) string {
	filled := int(pct / 100 * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	var color string
	switch {
	case pct >= 90:
		color = "#E74C3C"
	case pct >= 70:
		color = "#F39C12"
	default:
		color = "#2ECC71"
	}

	bar := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(repeat("█", filled))
	empty := ProgressEmpty.Render(repeat("░", width-filled))
	return bar + empty
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
