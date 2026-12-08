package prompt

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/inadiooouuu/command-crafter/internal/domain"
)

func sendKeys(m tea.Model, text string) tea.Model {
	for _, r := range text {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func sendSpecial(m tea.Model, t tea.KeyType) tea.Model {
	m, _ = m.Update(tea.KeyMsg{Type: t})
	return m
}

func TestCreateWizardSequenceFlow(t *testing.T) {
	deps := WizardDeps{
		BinDir: "/tmp/bin",
		CheckExists: func(name string) bool {
			return name == "taken"
		},
		CheckConflict: func(name string) (string, bool) {
			return "", false
		},
	}

	var m tea.Model = newCreateWizardModel(deps)

	m = sendKeys(m, "taken")
	m = sendSpecial(m, tea.KeyEnter)
	if wm := m.(createWizardModel); wm.step != stepName || wm.errMsg == "" {
		t.Fatalf("expected duplicate name error on stepName, got step=%v err=%q", wm.step, wm.errMsg)
	}

	for range "taken" {
		m = sendSpecial(m, tea.KeyBackspace)
	}
	m = sendKeys(m, "deploy")
	m = sendSpecial(m, tea.KeyEnter)

	m = sendKeys(m, "Build and ship")
	m = sendSpecial(m, tea.KeyEnter)

	m = sendSpecial(m, tea.KeyDown)
	m = sendSpecial(m, tea.KeyEnter)

	m = sendKeys(m, "go test ./...")
	m = sendSpecial(m, tea.KeyEnter)
	m = sendKeys(m, "go build .")
	m = sendSpecial(m, tea.KeyEnter)
	m = sendSpecial(m, tea.KeyEnter)

	m = sendKeys(m, "y")

	wm := m.(createWizardModel)
	if wm.step != stepDone || wm.canceled {
		t.Fatalf("expected stepDone without cancel, got step=%v canceled=%v", wm.step, wm.canceled)
	}
	if wm.name != "deploy" || typeChoices[wm.typeIdx] != domain.SequenceCommand || len(wm.steps) != 2 || !wm.wantSymlink {
		t.Fatalf("unexpected wizard state: %+v", wm)
	}
}

func TestCreateWizardScriptWithoutFile(t *testing.T) {
	deps := WizardDeps{BinDir: "/tmp/bin", CheckConflict: func(string) (string, bool) { return "", false }}

	var m tea.Model = newCreateWizardModel(deps)
	m = sendKeys(m, "backup")
	m = sendSpecial(m, tea.KeyEnter)
	m = sendSpecial(m, tea.KeyEnter)
	m = sendSpecial(m, tea.KeyDown)
	m = sendSpecial(m, tea.KeyDown)
	m = sendSpecial(m, tea.KeyEnter)
	m = sendSpecial(m, tea.KeyEnter)
	m = sendKeys(m, "n")

	wm := m.(createWizardModel)
	if wm.step != stepDone || wm.filePath != "" || typeChoices[wm.typeIdx] != domain.ScriptCommand {
		t.Fatalf("expected empty script path for script command, got %+v", wm)
	}
}
