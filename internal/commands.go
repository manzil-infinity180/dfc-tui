package internal

import (
	"context"
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/chainguard-dev/dfc/pkg/dfc"
	tea "github.com/charmbracelet/bubbletea"
)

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
