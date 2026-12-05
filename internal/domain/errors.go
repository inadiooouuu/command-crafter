package domain

import "errors"

var (
	// ErrCommandNotFound is returned when a command does not exist in storage.
	ErrCommandNotFound = errors.New("command not found")

	// ErrCommandAlreadyExists is returned when trying to create a command that already exists.
	ErrCommandAlreadyExists = errors.New("command already exists")

	// ErrInvalidCommandType is returned when the command type is not recognized.
	ErrInvalidCommandType = errors.New("invalid command type: must be 'shell', 'script', or 'sequence'")
)
