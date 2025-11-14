package internal

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m model) View() string {
	switch m.state {
	case stateMenu:
		return m.viewMenu()
	case stateFileInput:
		return m.viewFileInput()
	case stateConverter:
		return m.viewConverter()
	}
	return ""
}

func (m model) viewMenu() string {
	// Logo
	logoRendered := logoStyle.Render(logo)

	// Pipe separator
	pipe := pipeStyle.Render("│\n│\n│\n│\n│\n│\n│\n│\n│")

	// Menu
	var menu strings.Builder
	menu.WriteString("\n\n")
	for i, item := range m.menuItems {
		cursor := "  "
		if m.menuCursor == i {
			cursor = "> "
			menu.WriteString(selectedStyle.Render(cursor + item))
		} else {
			menu.WriteString(menuStyle.Render(cursor + item))
		}
		menu.WriteString("\n")
	}

	// Combine with pipe
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		logoRendered,
		pipe,
		menu.String(),
	)

	help := helpStyle.Render("\n\n↑/↓: navigate • enter: select • q: quit")

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content+help,
	)
}

func (m model) viewFileInput() string {
	title := "Enter Dockerfile path:"

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		m.fileInput.View(),
		"",
		helpStyle.Render("enter: load • esc: back • ctrl+c: quit"),
	)

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

func (m model) viewConverter() string {
	// Calculate equal pane width
	paneWidth := (m.width / 2) - 4

	// Titles
	leftTitle := titleStyle.Width(paneWidth).Render("📝 Original Dockerfile")
	rightTitle := titleStyle.Width(paneWidth).Render("🔐 Chainguard Version")

	// Panes with equal widths
	leftStyle := normalBorder
	rightStyle := normalBorder
	if m.focusLeft {
		leftStyle = focusedBorder
	} else {
		rightStyle = focusedBorder
	}
	/*
		leftPane := leftStyle.
			Width(paneWidth).
			Render(m.leftEditor.View())
	*/

	leftPane := leftStyle.
		Width(paneWidth).
		Height(m.height - 7).
		Render(m.leftEditor.View())

		/*
			rightPane := rightStyle.
			Width(paneWidth).
			Render(m.rightView.View())
		*/
	rightPane := rightStyle.
		Width(paneWidth).
		Height(m.height - 7).
		Render(m.rightView.View())

	// Status
	status := m.statusMsg
	if m.err != nil {
		status = errorStyle.Render("✗ " + m.err.Error())
	}

	// Help
	help := helpStyle.Render("ctrl+r: convert • tab: switch • ctrl+y: copy left • ctrl+p: copy right • esc: menu")

	// Layout
	titles := lipgloss.JoinHorizontal(lipgloss.Top, leftTitle, " ", rightTitle)
	panes := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		titles,
		panes,
		"",
		status,
		help,
	)
}
