package tui

import tea "github.com/charmbracelet/bubbletea"

func IsQuitKey(msg tea.KeyMsg) bool {
	switch msg.String() {
	case "ctrl+c", "esc":
		return true
	}
	return false
}

func Toggle(msg tea.KeyMsg, value *bool) bool {
	switch msg.String() {
	case "left", "right", "h", "l", "tab":
		*value = !*value
		return true
	}
	return false
}

func Move(msg tea.KeyMsg, index *int, count int) bool {
	switch msg.String() {
	case "up", "k":
		if *index > 0 {
			*index--
		}
		return true
	case "down", "j":
		if *index < count-1 {
			*index++
		}
		return true
	}
	return false
}
