package internal

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
)

// States
type state int

// Model
type model struct {
	state      state
	width      int
	height     int
	menuCursor int
	menuItems  []string

	// File picker
	fileInput textinput.Model

	// Converter
	leftEditor textarea.Model
	rightView  viewport.Model
	converted  string
	focusLeft  bool

	statusMsg string
	err       error
}

// Messages
type convertedMsg struct {
	content string
	err     error
}

type fileLoadedMsg struct {
	content string
	err     error
}

type copiedMsg struct {
	side string
}
