package prompt

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type confirmModel struct {
	question string
	warning  string
	choice   bool
	done     bool
	canceled bool
}

var (
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	questionStyle = lipgloss.NewStyle().Bold(true)
	activeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true).Underline(true)
	inactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

func (m confirmModel) Init() tea.Cmd {
	return nil
}

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			m.canceled = true
			m.done = true
			return m, tea.Quit
		case "y", "Y":
			m.choice = true
			m.done = true
			return m, tea.Quit
		case "n", "N":
			m.choice = false
			m.done = true
			return m, tea.Quit
		case "left", "right", "h", "l", "tab":
			m.choice = !m.choice
		case "enter":
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	if m.done {
		return ""
	}

	var out string
	if m.warning != "" {
		out += warnStyle.Render("⚠ "+m.warning) + "\n"
	}

	yes := inactiveStyle.Render("Yes")
	no := inactiveStyle.Render("No")
	if m.choice {
		yes = activeStyle.Render("[Yes]")
	} else {
		no = activeStyle.Render("[No]")
	}

	out += fmt.Sprintf("%s  %s  %s\n%s\n",
		questionStyle.Render(m.question),
		yes,
		no,
		hintStyle.Render("(←/→ or y/n, enter to confirm)"),
	)
	return out
}

// IsInteractive reports whether stdin is attached to a terminal.
func IsInteractive() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// Confirm displays an interactive Bubble Tea yes/no prompt and returns the user's choice.
func Confirm(question, warning string, defaultYes bool) (bool, error) {
	m := confirmModel{
		question: question,
		warning:  warning,
		choice:   defaultYes,
	}

	finalModel, err := tea.NewProgram(m).Run()
	if err != nil {
		return false, err
	}

	res, ok := finalModel.(confirmModel)
	if !ok || res.canceled {
		return false, nil
	}
	return res.choice, nil
}
