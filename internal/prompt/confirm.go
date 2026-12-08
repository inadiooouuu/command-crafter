package prompt

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/inadiooouuu/command-crafter/internal/tui"
)

type confirmModel struct {
	question string
	warning  string
	choice   bool
	done     bool
	canceled bool
	theme    tui.Theme
}

func (m confirmModel) Init() tea.Cmd { return nil }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if tui.IsQuitKey(key) || key.String() == "q" {
		m.canceled = true
		m.done = true
		return m, tea.Quit
	}

	switch key.String() {
	case "y", "Y":
		m.choice = true
		m.done = true
		return m, tea.Quit
	case "n", "N":
		m.choice = false
		m.done = true
		return m, tea.Quit
	case "enter":
		m.done = true
		return m, tea.Quit
	}

	tui.Toggle(key, &m.choice)
	return m, nil
}

func (m confirmModel) View() string {
	if m.done {
		return ""
	}

	out := ""
	if m.warning != "" {
		out += m.theme.Warning.Render("⚠ "+m.warning) + "\n"
	}

	yes, no := tui.YesNo(m.theme, m.choice)
	return out + fmt.Sprintf("%s  %s  %s\n%s\n",
		m.theme.Question.Render(m.question),
		yes,
		no,
		m.theme.Hint.Render("(←/→ or y/n, enter to confirm)"),
	)
}

func Confirm(question, warning string, defaultYes bool) (bool, error) {
	finalModel, err := tui.Run(confirmModel{
		question: question,
		warning:  warning,
		choice:   defaultYes,
		theme:    tui.DefaultTheme(),
	})
	if err != nil {
		return false, err
	}

	res, ok := finalModel.(confirmModel)
	if !ok || res.canceled {
		return false, nil
	}
	return res.choice, nil
}
