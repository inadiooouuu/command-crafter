package prompt

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/inadiooouuu/command-crafter/internal/domain"
)

type wizardStep int

const (
	stepName wizardStep = iota
	stepDesc
	stepType
	stepSteps
	stepSymlink
	stepDone
)

// WizardDeps supplies validation callbacks for the create wizard.
type WizardDeps struct {
	BinDir        string
	CheckExists   func(name string) bool
	CheckConflict func(name string) (string, bool)
}

// CreateResult holds the values collected by the interactive create wizard.
type CreateResult struct {
	Command     domain.Command
	FilePath    string
	WantSymlink bool
	Canceled    bool
}

type createWizardModel struct {
	deps         WizardDeps
	step         wizardStep
	input        string
	errMsg       string
	name         string
	description  string
	typeIdx      int
	steps        []string
	filePath     string
	wantSymlink  bool
	hasConflict  bool
	conflictPath string
	canceled     bool
}

var (
	doneMarkStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	errStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	typeChoices   = []domain.CommandType{domain.ShellCommand, domain.SequenceCommand, domain.ScriptCommand}
)

func newCreateWizardModel(deps WizardDeps) createWizardModel {
	return createWizardModel{
		deps: deps,
		step: stepName,
	}
}

func (m createWizardModel) Init() tea.Cmd {
	return nil
}

func (m createWizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.canceled = true
		m.step = stepDone
		return m, tea.Quit
	}

	switch m.step {
	case stepName, stepDesc, stepSteps:
		return m.updateTextStep(key)
	case stepType:
		return m.updateTypeStep(key)
	case stepSymlink:
		return m.updateSymlinkStep(key)
	}
	return m, nil
}

func (m createWizardModel) updateTextStep(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEnter:
		return m.submitTextStep()
	case tea.KeyBackspace:
		if len(m.input) > 0 {
			runes := []rune(m.input)
			m.input = string(runes[:len(runes)-1])
		}
		m.errMsg = ""
	case tea.KeySpace:
		m.input += " "
		m.errMsg = ""
	case tea.KeyRunes:
		m.input += string(key.Runes)
		m.errMsg = ""
	}
	return m, nil
}

func (m createWizardModel) submitTextStep() (tea.Model, tea.Cmd) {
	val := strings.TrimSpace(m.input)

	switch m.step {
	case stepName:
		if val == "" {
			m.errMsg = "command name cannot be empty"
			return m, nil
		}
		if strings.ContainsAny(val, " \t") {
			m.errMsg = "command name cannot contain spaces"
			return m, nil
		}
		if m.deps.CheckExists != nil && m.deps.CheckExists(val) {
			m.errMsg = fmt.Sprintf("command '%s' already exists", val)
			return m, nil
		}
		m.name = val
		m.input = ""
		m.errMsg = ""
		m.step = stepDesc

	case stepDesc:
		m.description = val
		m.input = ""
		m.errMsg = ""
		m.step = stepType

	case stepSteps:
		selectedType := typeChoices[m.typeIdx]
		switch selectedType {
		case domain.ShellCommand:
			if val == "" {
				m.errMsg = "command step cannot be empty"
				return m, nil
			}
			m.steps = []string{val}
			m.input = ""
			m.errMsg = ""
			m.enterSymlinkStep()

		case domain.SequenceCommand:
			if val == "" {
				if len(m.steps) == 0 {
					m.errMsg = "add at least one step"
					return m, nil
				}
				m.input = ""
				m.errMsg = ""
				m.enterSymlinkStep()
				return m, nil
			}
			m.steps = append(m.steps, val)
			m.input = ""
			m.errMsg = ""

		case domain.ScriptCommand:
			if val == "" {
				m.filePath = ""
				m.input = ""
				m.errMsg = ""
				m.enterSymlinkStep()
				return m, nil
			}
			info, err := os.Stat(val)
			if err != nil {
				m.errMsg = fmt.Sprintf("cannot access file: %v", err)
				return m, nil
			}
			if info.IsDir() {
				m.errMsg = "path must be a file, not a directory"
				return m, nil
			}
			m.filePath = val
			m.input = ""
			m.errMsg = ""
			m.enterSymlinkStep()
		}
	}

	return m, nil
}

func (m *createWizardModel) enterSymlinkStep() {
	if m.deps.CheckConflict != nil {
		m.conflictPath, m.hasConflict = m.deps.CheckConflict(m.name)
	}
	m.wantSymlink = false
	m.step = stepSymlink
}

func (m createWizardModel) updateTypeStep(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "up", "k":
		if m.typeIdx > 0 {
			m.typeIdx--
		}
	case "down", "j":
		if m.typeIdx < len(typeChoices)-1 {
			m.typeIdx++
		}
	case "enter":
		m.step = stepSteps
	}
	return m, nil
}

func (m createWizardModel) updateSymlinkStep(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "y", "Y":
		m.wantSymlink = true
		m.step = stepDone
		return m, tea.Quit
	case "n", "N":
		m.wantSymlink = false
		m.step = stepDone
		return m, tea.Quit
	case "left", "right", "h", "l", "tab":
		m.wantSymlink = !m.wantSymlink
	case "enter":
		m.step = stepDone
		return m, tea.Quit
	}
	return m, nil
}

func (m createWizardModel) View() string {
	var b strings.Builder

	if m.step > stepName {
		b.WriteString(fmt.Sprintf("%s %s %s\n", doneMarkStyle.Render("✓"), hintStyle.Render("Command name:"), m.name))
	}
	if m.step > stepDesc {
		desc := m.description
		if desc == "" {
			desc = "(none)"
		}
		b.WriteString(fmt.Sprintf("%s %s %s\n", doneMarkStyle.Render("✓"), hintStyle.Render("Description:"), desc))
	}
	if m.step > stepType {
		b.WriteString(fmt.Sprintf("%s %s %s\n", doneMarkStyle.Render("✓"), hintStyle.Render("Type:"), typeChoices[m.typeIdx]))
	}
	if m.step > stepSteps {
		summary := strings.Join(m.steps, " → ")
		if typeChoices[m.typeIdx] == domain.ScriptCommand {
			summary = m.filePath
			if summary == "" {
				summary = m.name + " (edited in $EDITOR)"
			}
		}
		b.WriteString(fmt.Sprintf("%s %s %s\n", doneMarkStyle.Render("✓"), hintStyle.Render("Steps:"), summary))
	}

	switch m.step {
	case stepName:
		b.WriteString(fmt.Sprintf("%s %s%s\n", questionStyle.Render("? Command name:"), m.input, cursorStyle.Render("▌")))
	case stepDesc:
		b.WriteString(fmt.Sprintf("%s %s%s\n", questionStyle.Render("? Description (optional):"), m.input, cursorStyle.Render("▌")))
	case stepType:
		b.WriteString(questionStyle.Render("? Select command type:") + "\n")
		for i, t := range typeChoices {
			prefix := "  "
			label := string(t)
			if i == m.typeIdx {
				prefix = activeStyle.Render("> ")
				label = activeStyle.Render(label)
			}
			b.WriteString(fmt.Sprintf("%s%s\n", prefix, label))
		}
		b.WriteString(hintStyle.Render("(↑/↓ to move, enter to select)") + "\n")
	case stepSteps:
		switch typeChoices[m.typeIdx] {
		case domain.ShellCommand:
			b.WriteString(fmt.Sprintf("%s %s%s\n", questionStyle.Render("? Shell command:"), m.input, cursorStyle.Render("▌")))
		case domain.SequenceCommand:
			for i, s := range m.steps {
				b.WriteString(fmt.Sprintf("  %s %s\n", hintStyle.Render(fmt.Sprintf("%d.", i+1)), s))
			}
			b.WriteString(fmt.Sprintf("%s %s%s\n", questionStyle.Render(fmt.Sprintf("? Step %d (empty enter to finish):", len(m.steps)+1)), m.input, cursorStyle.Render("▌")))
		case domain.ScriptCommand:
			b.WriteString(fmt.Sprintf("%s %s%s\n", questionStyle.Render("? Script file path (empty = name after command and open editor):"), m.input, cursorStyle.Render("▌")))
		}
	case stepSymlink:
		if m.hasConflict {
			b.WriteString(warnStyle.Render(fmt.Sprintf("⚠ '%s' already exists in PATH at %s", m.name, m.conflictPath)) + "\n")
		}
		yes := inactiveStyle.Render("Yes")
		no := inactiveStyle.Render("No")
		if m.wantSymlink {
			yes = activeStyle.Render("[Yes]")
		} else {
			no = activeStyle.Render("[No]")
		}
		b.WriteString(fmt.Sprintf("%s  %s  %s\n%s\n",
			questionStyle.Render(fmt.Sprintf("? Create symlink in %s?", m.deps.BinDir)),
			yes,
			no,
			hintStyle.Render("(←/→ or y/n, enter to confirm)"),
		))
	}

	if m.errMsg != "" {
		b.WriteString(errStyle.Render("✗ "+m.errMsg) + "\n")
	}

	return b.String()
}

// RunCreateWizard runs the interactive Vite-style prompt for creating a command.
func RunCreateWizard(deps WizardDeps) (CreateResult, error) {
	m := newCreateWizardModel(deps)
	finalModel, err := tea.NewProgram(m).Run()
	if err != nil {
		return CreateResult{}, err
	}

	res, ok := finalModel.(createWizardModel)
	if !ok || res.canceled {
		return CreateResult{Canceled: true}, nil
	}

	return CreateResult{
		Command: domain.Command{
			Name:        res.name,
			Description: res.description,
			Type:        typeChoices[res.typeIdx],
			Steps:       res.steps,
		},
		FilePath:    res.filePath,
		WantSymlink: res.wantSymlink,
	}, nil
}
