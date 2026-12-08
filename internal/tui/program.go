package tui

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"
)

func Run(m tea.Model) (tea.Model, error) {
	return tea.NewProgram(m).Run()
}

func IsInteractive() bool {
	return term.IsTerminal(os.Stdin.Fd())
}
