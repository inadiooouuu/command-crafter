package prompt

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/inadiooouuu/command-crafter/internal/tui"
)

func (m createWizardModel) Init() tea.Cmd { return nil }

func (m createWizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if tui.IsQuitKey(key) {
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
		m.submitText()
	case tea.KeyBackspace:
		if runes := []rune(m.input); len(runes) > 0 {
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

func (m createWizardModel) updateTypeStep(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if tui.Move(key, &m.typeIdx, len(m.choices)) {
		return m, nil
	}
	if key.String() == "enter" {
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
	case "enter":
		m.step = stepDone
		return m, tea.Quit
	}
	tui.Toggle(key, &m.wantSymlink)
	return m, nil
}

func RunCreateWizard(deps WizardDeps) (CreateResult, error) {
	finalModel, err := tui.Run(newCreateWizardModel(deps))
	if err != nil {
		return CreateResult{}, err
	}

	res, ok := finalModel.(createWizardModel)
	if !ok {
		return CreateResult{Canceled: true}, nil
	}
	return res.result(), nil
}
