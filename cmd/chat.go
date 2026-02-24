package cmd

import (
	"fmt"
	"strings"

	"claudio/pkg/inference"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

func startChat() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
	}
}

type ChatModel struct {
	viewport      viewport.Model
	textarea      textarea.Model
	messages      []string
	err           error
	showOptions   bool
	options       []string
	cursor        int
	agent         *inference.Agent
	spinner       spinner.Model
	loading       bool
	status        string
	sub           chan tea.Msg
	activeContent string // Content currently being streamed
}

type AgentMsg string
type AgentErr error
type ProgressMsg string
type StreamMsg string

func initialModel() ChatModel {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 280

	ta.SetWidth(30)
	ta.SetHeight(3)

	// Remove cursor line styling
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.ShowLineNumbers = false

	vp := viewport.New(30, 5)
	vp.SetContent(`Welcome to the chat!
Type a message and press Enter to send.`)

	ta.KeyMap.InsertNewline.SetEnabled(false)

	// Initialize Agent
	provider := viper.GetString("provider")
	apiKey, _ := GetAPIKey()
	modelName := viper.GetString("model")
	if modelName == "" {
		modelName = "llama3"
	}

	client, err := inference.NewClient(provider, apiKey, modelName)
	var agent *inference.Agent
	if err == nil {
		agent = inference.NewAgent(client, nil)
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return ChatModel{
		textarea:      ta,
		messages:      []string{},
		viewport:      vp,
		err:           err,
		showOptions:   false,
		options:       []string{"Resume", "Clear History", "Exit"},
		cursor:        0,
		agent:         agent,
		spinner:       s,
		loading:       false,
		status:        "",
		sub:           nil,
		activeContent: "",
	}
}

func (m ChatModel) Init() tea.Cmd {
	return textarea.Blink
}

func generateResponse(agent *inference.Agent, prompt string, sub chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		defer close(sub)
		if agent == nil {
			return AgentErr(fmt.Errorf("agent not initialized"))
		}
		
		err := agent.GenerateStream(prompt, func(chunk string) {
			sub <- StreamMsg(chunk)
		}, func(progress string) {
			sub <- ProgressMsg(progress)
		})

		if err != nil {
			return AgentErr(err)
		}
		
		return AgentMsg("Done")
	}
}

func waitForActivity(sub chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-sub
		if !ok {
			return nil
		}
		return msg
	}
}

func (m ChatModel) renderMessage(role, content string) string {
	width := m.viewport.Width
	if width == 0 {
		width = 80
	}
	
	r, _ := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width-4),
	)

	md := fmt.Sprintf("**%s**\n%s", role, content)
	out, err := r.Render(md)
	if err != nil {
		return fmt.Sprintf("%s: %s", role, content)
	}
	return strings.TrimRight(out, "\n")
}

func (m ChatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showOptions {
			switch msg.String() {
			case "up":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down":
				if m.cursor < len(m.options)-1 {
					m.cursor++
				}
			case "enter":
				switch m.options[m.cursor] {
				case "Resume":
					m.showOptions = false
					m.textarea.Focus()
				case "Clear History":
					m.messages = []string{}
					m.viewport.SetContent("History cleared.")
					m.showOptions = false
					m.textarea.Focus()
				case "Exit":
					return m, tea.Quit
				}
			case "esc":
				m.showOptions = false
				m.textarea.Focus()
			}
			return m, nil
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			m.showOptions = true
			m.textarea.Blur()
			return m, nil
		case tea.KeyEnter:
			if m.textarea.Value() == "" {
				return m, nil
			}
			userMsg := m.textarea.Value()
			m.messages = append(m.messages, m.renderMessage("You", userMsg))
			m.viewport.SetContent(strings.Join(m.messages, ""))
			m.textarea.Reset()
			m.viewport.GotoBottom()
			
			m.loading = true
			m.status = "Thinking..."
			m.sub = make(chan tea.Msg)
			m.activeContent = ""

			return m, tea.Batch(
				tiCmd, 
				generateResponse(m.agent, userMsg, m.sub), 
				waitForActivity(m.sub),
				m.spinner.Tick,
			)
		}

	case StreamMsg:
		m.activeContent += string(msg)
		// Live render the streaming content
		// We append it to existing messages for the viewport
		fullView := strings.Join(m.messages, "") + "\n" + m.renderMessage("Claudio", m.activeContent)
		m.viewport.SetContent(fullView)
		m.viewport.GotoBottom()
		
		if m.loading && m.sub != nil {
			return m, waitForActivity(m.sub)
		}
		return m, nil

	case ProgressMsg:
		m.status = string(msg)
		if m.loading && m.sub != nil {
			return m, waitForActivity(m.sub)
		}
		return m, nil

	case AgentMsg:
		m.loading = false
		// Finalize the message
		if m.activeContent != "" {
			m.messages = append(m.messages, m.renderMessage("Claudio", m.activeContent))
			m.activeContent = ""
		}
		m.viewport.SetContent(strings.Join(m.messages, ""))
		m.viewport.GotoBottom()
		return m, nil

	case AgentErr:
		m.loading = false
		m.messages = append(m.messages, m.renderMessage("Error", msg.Error()))
		m.viewport.SetContent(strings.Join(m.messages, ""))
		m.viewport.GotoBottom()
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case error:
		m.err = msg
		return m, nil
		
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.textarea.SetWidth(msg.Width)
		m.viewport.Height = msg.Height - m.textarea.Height() - 2
	}

	return m, tea.Batch(tiCmd, vpCmd)
}

func (m ChatModel) View() string {
	if m.showOptions {
		s := "Options Menu (Press Esc to close)\n\n"
		for i, choice := range m.options {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
			}
			checked := " "
			s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
		}
		return s
	}

	spinnerView := ""
	if m.loading {
		spinnerView = fmt.Sprintf(" %s %s", m.spinner.View(), m.status)
	}

	return fmt.Sprintf(
		"%s\n%s\n%s",
		m.viewport.View(),
		spinnerView,
		m.textarea.View(),
	) + "\n\n"
}
