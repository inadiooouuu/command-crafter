package domain

// CommandType represents the type of command execution strategy.
type CommandType string

const (
	// ShellCommand executes a single shell command.
	ShellCommand CommandType = "shell"
	// ScriptCommand executes a script file (.sh or .bat).
	ScriptCommand CommandType = "script"
	// SequenceCommand executes multiple commands sequentially.
	SequenceCommand CommandType = "sequence"
)

// ValidCommandTypes holds all valid command types for validation.
var ValidCommandTypes = []CommandType{ShellCommand, ScriptCommand, SequenceCommand}

// IsValidCommandType checks whether a given string is a valid CommandType.
func IsValidCommandType(t string) bool {
	for _, valid := range ValidCommandTypes {
		if CommandType(t) == valid {
			return true
		}
	}
	return false
}

// Command represents a user-defined CLI command with its execution steps.
type Command struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Type        CommandType `json:"type"`
	Steps       []string    `json:"steps"`
}
