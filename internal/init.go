package internal

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func InitialModel() model {
	// Menu items
	items := []string{
		"📁 Try Your Own File",
		"🐍 Python Example",
		"🐹 Go Example",
		"📦 Node.js Example",
		"🦀 Rust Example",
		"☕ Java Example",
		"🅰️ Angular Example",
	}

	fi := textinput.New()
	fi.Placeholder = "/path/to/Dockerfile"
	fi.Focus()
	fi.CharLimit = 256
	fi.Width = 50

	// Text editor
	ta := textarea.New()
	ta.ShowLineNumbers = true
	ta.Focus()

	ta.KeyMap.LineNext = key.NewBinding(key.WithKeys("down"))
	ta.KeyMap.LinePrevious = key.NewBinding(key.WithKeys("up"))
	// Viewport
	vp := viewport.New(50, 20)

	return model{
		state:      stateMenu,
		menuItems:  items,
		menuCursor: 0,
		fileInput:  fi,
		leftEditor: ta,
		rightView:  vp,
		focusLeft:  true,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
	)
}
