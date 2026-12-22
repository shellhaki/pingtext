package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/shellhaki/pingtext/internal/clipboard"
)

type model struct {
	text     string
	viewport viewport.Model
	ready    bool
	copied   bool
	copiedOK bool
	showErr  bool
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true)
	hintStyle   = lipgloss.NewStyle().Faint(true)
	statusOK    = lipgloss.NewStyle().Bold(true)
	statusFail  = lipgloss.NewStyle().Bold(true)
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#e06c75"))
	faintStyle  = lipgloss.NewStyle().Faint(true)
	contentList = []string{
		"  c    copy instructions to clipboard",
		"  ↑/↓   scroll",
		"  q    quit",
	}
)

func New(text string) tea.Model {
	m := model{text: text}
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport = viewport.New(msg.Width, msg.Height-7)
		m.viewport.SetContent(m.text)
		m.ready = true
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "c":
			err := clipboard.Copy(m.text)
			m.copied = true
			m.copiedOK = err == nil
			m.showErr = err != nil
		}
	}
	if m.ready {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) View() string {
	if !m.ready {
		return "initializing...\n"
	}
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("pingtext"))
	sb.WriteString("\n")
	sb.WriteString(faintStyle.Render("Instructions for your AI coding agent — write pingtext.md in the project root."))
	sb.WriteString("\n\n")
	sb.WriteString(m.viewport.View())
	sb.WriteString("\n")
	if m.copied && m.copiedOK {
		sb.WriteString(statusOK.Render("Copied to clipboard. Paste it into your coding agent."))
		sb.WriteString("\n")
	} else if m.showErr {
		sb.WriteString(errStyle.Render("Clipboard failed. Select and copy the text above."))
		sb.WriteString("\n")
	}
	for _, line := range contentList {
		sb.WriteString(hintStyle.Render(line))
		sb.WriteString("\n")
	}
	return sb.String()
}

func Run(text string) error {
	p := tea.NewProgram(New(text), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}
