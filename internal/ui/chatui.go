package ui

import (
	"fmt"
	"strings"
	"termigpt/internal/api"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	messages []string
	viewport viewport.Model
	textarea textarea.Model
	err      error
}

func InitialModel() model {
	ta := textarea.New()
	ta.Placeholder = "Type your message..."
	ta.Focus()

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(1)

	return model{
		messages: []string{"💬 Welcome to TermiGPT chat mode!"},
		viewport: vp,
		textarea: ta,
	}
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "enter":
			input := strings.TrimSpace(m.textarea.Value())
			if input == "" {
				break
			}

			m.messages = append(m.messages, fmt.Sprintf("you › %s", input))
			response := api.QueryGemini(input)
			m.messages = append(m.messages, fmt.Sprintf("ai › %s", response))
			m.textarea.SetValue("")
		}
	}

	m.textarea, cmd = m.textarea.Update(msg)
	m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
	return m, cmd
}

func (m model) View() string {
	return fmt.Sprintf("%s\n\n%s", m.viewport.View(), m.textarea.View())
}

func RunChatUI() {
	p := tea.NewProgram(InitialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running chat:", err)
	}
}
