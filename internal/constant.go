package internal

import "github.com/charmbracelet/lipgloss"

const (
	stateMenu state = iota
	stateFileInput
	stateConverter
)

const org = "example.com"

// Styles
var (
	logoStyle = lipgloss.NewStyle().
		// Foreground(lipgloss.Color("212")).
		Foreground(lipgloss.Color("33")).
		Bold(true).
		Padding(0, 2)

	pipeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
		// Foreground(lipgloss.Color("33")).
		Padding(0, 2)

	menuStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
		// Foreground(lipgloss.Color("33")).
		Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
		// Foreground(lipgloss.Color("33")).
		Bold(true).
		Padding(0, 1)

	titleStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("212")).
			Foreground(lipgloss.Color("0")).
			Bold(true).
			Padding(0, 1)

	focusedBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("212")).
		// Foreground(lipgloss.Color("33")).
		Padding(0, 1)

	normalBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
)
