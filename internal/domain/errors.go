package domain

import "errors"

var (
	ErrCommandNotFound      = errors.New("command not found")
	ErrCommandAlreadyExists = errors.New("command already exists")
	ErrInvalidCommandType   = errors.New("invalid command type: must be 'shell', 'script', or 'sequence'")
	ErrNoSteps              = errors.New("command must have at least one step")
)
