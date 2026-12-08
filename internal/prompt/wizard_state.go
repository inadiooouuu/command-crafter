package prompt

import (
	"fmt"
	"os"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/tui"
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

type WizardDeps struct {
	BinDir        string
	CheckExists   func(name string) bool
	CheckConflict func(name string) (string, bool)
	Choices       []domain.CommandType
	Theme         *tui.Theme
}

type CreateResult struct {
	Command     domain.Command
	FilePath    string
	WantSymlink bool
	Canceled    bool
}

type createWizardModel struct {
	deps         WizardDeps
	theme        tui.Theme
	choices      []domain.CommandType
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

func newCreateWizardModel(deps WizardDeps) createWizardModel {
	if len(deps.Choices) == 0 {
		deps.Choices = domain.CommandTypes
	}

	theme := tui.DefaultTheme()
	if deps.Theme != nil {
		theme = *deps.Theme
	}

	return createWizardModel{deps: deps, theme: theme, choices: deps.Choices, step: stepName}
}

func (m *createWizardModel) selectedType() domain.CommandType {
	return m.choices[m.typeIdx]
}

func (m *createWizardModel) submitText() {
	val := strings.TrimSpace(m.input)

	switch m.step {
	case stepName:
		switch {
		case val == "":
			m.errMsg = "command name cannot be empty"
		case strings.ContainsAny(val, " \t"):
			m.errMsg = "command name cannot contain spaces"
		case m.deps.CheckExists != nil && m.deps.CheckExists(val):
			m.errMsg = fmt.Sprintf("command '%s' already exists", val)
		default:
			m.name = val
			m.clearInput()
			m.step = stepDesc
		}

	case stepDesc:
		m.description = val
		m.clearInput()
		m.step = stepType

	case stepSteps:
		m.submitSteps(val)
	}
}

func (m *createWizardModel) submitSteps(val string) {
	switch m.selectedType() {
	case domain.ShellCommand:
		if val == "" {
			m.errMsg = "command step cannot be empty"
			return
		}
		m.steps = []string{val}
		m.clearInput()
		m.enterSymlinkStep()

	case domain.SequenceCommand:
		if val != "" {
			m.steps = append(m.steps, val)
			m.clearInput()
			return
		}
		if len(m.steps) == 0 {
			m.errMsg = "add at least one step"
			return
		}
		m.clearInput()
		m.enterSymlinkStep()

	case domain.ScriptCommand:
		if val == "" {
			m.filePath = ""
			m.clearInput()
			m.enterSymlinkStep()
			return
		}
		info, err := os.Stat(val)
		if err != nil {
			m.errMsg = fmt.Sprintf("cannot access file: %v", err)
			return
		}
		if info.IsDir() {
			m.errMsg = "path must be a file, not a directory"
			return
		}
		m.filePath = val
		m.clearInput()
		m.enterSymlinkStep()
	}
}

func (m *createWizardModel) clearInput() {
	m.input = ""
	m.errMsg = ""
}

func (m *createWizardModel) enterSymlinkStep() {
	if m.deps.CheckConflict != nil {
		m.conflictPath, m.hasConflict = m.deps.CheckConflict(m.name)
	}
	m.wantSymlink = false
	m.step = stepSymlink
}

func (m *createWizardModel) result() CreateResult {
	if m.canceled {
		return CreateResult{Canceled: true}
	}
	return CreateResult{
		Command: domain.Command{
			Name:        m.name,
			Description: m.description,
			Type:        m.selectedType(),
			Steps:       m.steps,
		},
		FilePath:    m.filePath,
		WantSymlink: m.wantSymlink,
	}
}
