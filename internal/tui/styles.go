package tui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Done     lipgloss.Style
	Error    lipgloss.Style
	Cursor   lipgloss.Style
	Warning  lipgloss.Style
	Question lipgloss.Style
	Active   lipgloss.Style
	Inactive lipgloss.Style
	Hint     lipgloss.Style
}

func DefaultTheme() Theme {
	return Theme{
		Done:     lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true),
		Error:    lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true),
		Cursor:   lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true),
		Warning:  lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true),
		Question: lipgloss.NewStyle().Bold(true),
		Active:   lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true).Underline(true),
		Inactive: lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		Hint:     lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
	}
}
