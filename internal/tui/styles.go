package tui

import "charm.land/lipgloss/v2"

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		MarginBottom(1)

	cursorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#04B575"))

	domainStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA"))

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		MarginTop(1)

	statusStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#04B575")).
		Bold(true)
)
