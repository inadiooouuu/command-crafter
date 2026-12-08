package domain

type CommandType string

const (
	ShellCommand    CommandType = "shell"
	ScriptCommand   CommandType = "script"
	SequenceCommand CommandType = "sequence"
)

var CommandTypes = []CommandType{ShellCommand, SequenceCommand, ScriptCommand}

func (t CommandType) Valid() bool {
	for _, valid := range CommandTypes {
		if t == valid {
			return true
		}
	}
	return false
}

type Command struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Type        CommandType `json:"type"`
	Steps       []string    `json:"steps"`
}

func (c Command) Validate() error {
	if !c.Type.Valid() {
		return ErrInvalidCommandType
	}
	if len(c.Steps) == 0 {
		return ErrNoSteps
	}
	return nil
}
