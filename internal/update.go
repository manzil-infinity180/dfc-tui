package internal

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateMenu:
		return m.updateMenu(msg)
	case stateFileInput:
		return m.updateFileInput(msg)
	case stateConverter:
		return m.updateConverter(msg)
	}
	return m, nil
}

func (m model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.menuCursor > 0 {
				m.menuCursor--
			}

		case "down", "j":
			if m.menuCursor < len(m.menuItems)-1 {
				m.menuCursor++
			}

		case "enter":
			if m.menuCursor == 0 {
				// Try your own file - open file picker
				m.state = stateFileInput
				return m, nil
			}

			// Load example
			var example string
			switch m.menuCursor {
			case 1:
				example = examples["Python"]
			case 2:
				example = examples["Go"]
			case 3:
				example = examples["Node.js"]
			case 4:
				example = examples["Rust"]
			case 5:
				example = examples["Java"]
			case 6:
				example = examples["Angular"]
			}

			m.leftEditor.SetValue(example)
			m.state = stateConverter
			m.statusMsg = "Example loaded"
			return m, convertDockerfile(example)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m model) updateFileInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.state = stateMenu
			m.fileInput.SetValue("")
			return m, nil
		case "enter":
			path := strings.TrimSpace(m.fileInput.Value())
			if path != "" {
				m.state = stateConverter
				m.statusMsg = "Loading: " + filepath.Base(path)
				return m, loadFile(path)
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	m.fileInput, cmd = m.fileInput.Update(msg)
	return m, cmd
}
func (m model) updateConverter(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.state = stateMenu
			m.leftEditor.Reset()
			m.rightView.SetContent("")
			m.converted = ""
			m.statusMsg = ""
			m.err = nil
			return m, nil

		case "tab":
			m.focusLeft = !m.focusLeft
			if m.focusLeft {
				m.leftEditor.Focus()
			} else {
				m.leftEditor.Blur()
			}

		case "ctrl+r":
			input := m.leftEditor.Value()
			if strings.TrimSpace(input) == "" {
				m.err = fmt.Errorf("input is empty")
				return m, nil
			}
			m.statusMsg = "Converting..."
			m.err = nil
			return m, convertDockerfile(input)

		case "ctrl+y":
			// Copy left pane
			return m, copyToClipboard(m.leftEditor.Value(), "left")

		case "ctrl+p":
			// Copy right pane
			if m.converted != "" {
				return m, copyToClipboard(m.converted, "right")
			}
		}

	case convertedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.rightView.SetContent("Error: " + msg.err.Error())
		} else {
			m.converted = msg.content
			m.rightView.SetContent(msg.content)
			m.statusMsg = "✓ Converted"
			m.err = nil
		}

	case fileLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.state = stateMenu
		} else {
			m.leftEditor.SetValue(msg.content)
			m.statusMsg = "File loaded"
			return m, convertDockerfile(msg.content)
		}

	case copiedMsg:
		if msg.side == "left" {
			m.statusMsg = "✓ Copied original"
		} else if msg.side == "right" {
			m.statusMsg = "✓ Copied converted"
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Equal pane sizes - subtract borders and padding
		paneWidth := (m.width / 2) - 4
		paneHeight := m.height - 7

		m.leftEditor.SetWidth(paneWidth)
		m.leftEditor.SetHeight(paneHeight)
		m.rightView.Width = paneWidth
		m.rightView.Height = paneHeight
	}

	// Update components
	if m.focusLeft {
		var cmd tea.Cmd
		m.leftEditor, cmd = m.leftEditor.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		var cmd tea.Cmd
		m.rightView, cmd = m.rightView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}
