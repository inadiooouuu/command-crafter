package tui

import (
	"fmt"
	"strings"
)

func ChoiceList(theme Theme, labels []string, selected int) string {
	var b strings.Builder
	for i, label := range labels {
		prefix, text := "  ", label
		if i == selected {
			prefix = theme.Active.Render("> ")
			text = theme.Active.Render(label)
		}
		fmt.Fprintf(&b, "%s%s\n", prefix, text)
	}
	return b.String()
}

func YesNo(theme Theme, yes bool) (string, string) {
	if yes {
		return theme.Active.Render("[Yes]"), theme.Inactive.Render("No")
	}
	return theme.Inactive.Render("Yes"), theme.Active.Render("[No]")
}
