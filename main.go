package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/chainguard-dev/dfc/pkg/dfc"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const org = "example.com"

// States
type state int

const (
	stateMenu state = iota
	stateFileInput
	stateConverter
)

// Examples
var examples = map[string]string{
	"Python": `FROM python:3.11
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY . .
CMD ["python", "app.py"]`,

	"Go": `FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .
FROM alpine:latest
COPY --from=builder /app/main /main
CMD ["/main"]`,

	"Node.js": `FROM node:20
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
EXPOSE 3000
CMD ["node", "server.js"]`,

	"Rust": `FROM rust:1.75 AS builder
WORKDIR /app
COPY Cargo.toml Cargo.lock ./
RUN cargo fetch
COPY . .
RUN cargo build --release
FROM debian:bookworm-slim
COPY --from=builder /app/target/release/app /app
CMD ["/app"]`,

	"Java": `FROM maven:3.9-eclipse-temurin-17 AS build
WORKDIR /app
COPY pom.xml .
RUN mvn dependency:go-offline
COPY src ./src
RUN mvn package -DskipTests
FROM eclipse-temurin:17-jre
COPY --from=build /app/target/*.jar app.jar
CMD ["java", "-jar", "app.jar"]`,
}

const logo = `
                .;okO00Oxo;.          
               lKW0xolccldkKWKc              
             dWKo;xXWWK;;;;::xXWo             
           'NNooxcKNXOl;;::::::xWX.           
          :MK:lN0c;;;;;:::::::::lXM,          
         ,MK;;;;;;;;;::::::::::::cXM.         
         WN:;;;;;;:::::::::::ccccclWW         
        :Md;;;;;kK0OXOc::::dK00KKockM;        
        xM:;;;;oM::cOWk:::cMxcckNXcoMo        
        ;Ml;;:::KKxx0Xl::ccOXkxONxcxM'        
         0X::::::lddl::cccccldxdlclNk         
    ':oOXWXx:::::::::cccccccccccclONWXko:'    
 dXWKOxol::::::::::cccccccccccclllllldxOKXWXo 
XWl;;::::::::::::ccccccccccccllllllllllloooxMO
 00xdolll::::::ccccccccccccllllllllllddxxkOXO 
     ;MNo::::cccclOccccccllOollllllloxWM,     
      MO:::cccclOWNccclllllWWOolllooooKM      
       ;N0OO0KN.  M0llllllKW  'NK000KN'       
                   lNkddON:                   

  		  Dockerfile Converter
`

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

// Styles
var (
	logoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true).
			Padding(0, 2)

	pipeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Padding(0, 2)

	menuStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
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

func initialModel() model {
	// Menu items
	items := []string{
		"📁 Try Your Own File",
		"🐍 Python Example",
		"🐹 Go Example",
		"📦 Node.js Example",
		"🦀 Rust Example",
		"☕ Java Example",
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

// Commands
func convertDockerfile(input string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		raw := []byte(strings.TrimSpace(input))

		dockerfile, err := dfc.ParseDockerfile(ctx, raw)
		if err != nil {
			return convertedMsg{err: err}
		}

		converted, err := dockerfile.Convert(ctx, dfc.Options{
			Organization: org,
		})
		if err != nil {
			return convertedMsg{err: err}
		}

		return convertedMsg{content: converted.String()}
	}
}

func loadFile(path string) tea.Cmd {
	return func() tea.Msg {
		content, err := os.ReadFile(path)
		if err != nil {
			return fileLoadedMsg{err: err}
		}
		return fileLoadedMsg{content: string(content)}
	}
}

func copyToClipboard(content string, side string) tea.Cmd {
	return func() tea.Msg {
		err := clipboard.WriteAll(content)
		if err != nil {
			return copiedMsg{}
		}
		return copiedMsg{side: side}
	}
}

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

func main() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
