package prompt

import (
	"fmt"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/tui"
)

func (m createWizardModel) View() string {
	var b strings.Builder
	m.renderSummary(&b)
	m.renderStep(&b)

	if m.errMsg != "" {
		b.WriteString(m.theme.Error.Render("✗ "+m.errMsg) + "\n")
	}
	return b.String()
}

func (m createWizardModel) renderSummary(b *strings.Builder) {
	done := m.theme.Done.Render("✓")

	if m.step > stepName {
		fmt.Fprintf(b, "%s %s %s\n", done, m.theme.Hint.Render("Command name:"), m.name)
	}
	if m.step > stepDesc {
		desc := m.description
		if desc == "" {
			desc = "(none)"
		}
		fmt.Fprintf(b, "%s %s %s\n", done, m.theme.Hint.Render("Description:"), desc)
	}
	if m.step > stepType {
		fmt.Fprintf(b, "%s %s %s\n", done, m.theme.Hint.Render("Type:"), m.selectedType())
	}
	if m.step > stepSteps {
		summary := strings.Join(m.steps, " → ")
		if m.selectedType() == domain.ScriptCommand {
			summary = m.filePath
			if summary == "" {
				summary = m.name + " (edited in $EDITOR)"
			}
		}
		fmt.Fprintf(b, "%s %s %s\n", done, m.theme.Hint.Render("Steps:"), summary)
	}
}

func (m createWizardModel) renderStep(b *strings.Builder) {
	switch m.step {
	case stepName:
		m.renderPrompt(b, "Command name:")
	case stepDesc:
		m.renderPrompt(b, "Description (optional):")
	case stepType:
		b.WriteString(m.theme.Question.Render("? Select command type:") + "\n")
		b.WriteString(tui.ChoiceList(m.theme, commandTypeLabels(m.choices), m.typeIdx))
		b.WriteString(m.theme.Hint.Render("(↑/↓ to move, enter to select)") + "\n")
	case stepSteps:
		m.renderStepsStep(b)
	case stepSymlink:
		m.renderSymlinkStep(b)
	}
}

func (m createWizardModel) renderPrompt(b *strings.Builder, question string) {
	fmt.Fprintf(b, "%s %s%s\n", m.theme.Question.Render("? "+question), m.input, m.theme.Cursor.Render("▌"))
}

func (m createWizardModel) renderStepsStep(b *strings.Builder) {
	switch m.selectedType() {
	case domain.ShellCommand:
		m.renderPrompt(b, "Shell command:")
	case domain.SequenceCommand:
		for i, step := range m.steps {
			fmt.Fprintf(b, "  %s %s\n", m.theme.Hint.Render(fmt.Sprintf("%d.", i+1)), step)
		}
		m.renderPrompt(b, fmt.Sprintf("Step %d (empty enter to finish):", len(m.steps)+1))
	case domain.ScriptCommand:
		m.renderPrompt(b, "Script file path (empty = name after command and open editor):")
	}
}

func (m createWizardModel) renderSymlinkStep(b *strings.Builder) {
	if m.hasConflict {
		b.WriteString(m.theme.Warning.Render(fmt.Sprintf("⚠ '%s' already exists in PATH at %s", m.name, m.conflictPath)) + "\n")
	}

	yes, no := tui.YesNo(m.theme, m.wantSymlink)
	fmt.Fprintf(b, "%s  %s  %s\n%s\n",
		m.theme.Question.Render(fmt.Sprintf("? Create symlink in %s?", m.deps.BinDir)),
		yes,
		no,
		m.theme.Hint.Render("(←/→ or y/n, enter to confirm)"),
	)
}

func commandTypeLabels(choices []domain.CommandType) []string {
	labels := make([]string, len(choices))
	for i, choice := range choices {
		labels[i] = string(choice)
	}
	return labels
}
