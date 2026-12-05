package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Level represents log severity levels.
type Level int

const (
	INFO Level = iota
	WARN
	ERROR
)

// String returns the display name for a log level.
func (l Level) String() string {
	switch l {
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// colorCode returns ANSI color code for console output.
func (l Level) colorCode() string {
	switch l {
	case INFO:
		return "\033[36m" // Cyan
	case WARN:
		return "\033[33m" // Yellow
	case ERROR:
		return "\033[31m" // Red
	default:
		return "\033[0m"
	}
}

const colorReset = "\033[0m"

// Logger provides structured logging to both console and file.
type Logger struct {
	fileLogger *log.Logger
	logFile    *os.File
}

// New creates a new Logger that writes to a log file in the given config directory.
func New(configDir string) (*Logger, error) {
	logPath := filepath.Join(configDir, "crafter.log")

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	fileLogger := log.New(f, "", 0)

	return &Logger{
		fileLogger: fileLogger,
		logFile:    f,
	}, nil
}

// Close closes the log file handle.
func (l *Logger) Close() {
	if l.logFile != nil {
		l.logFile.Close()
	}
}

// log writes a message to both console and file.
func (l *Logger) log(level Level, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf(format, args...)

	// Console output with color
	fmt.Fprintf(os.Stderr, "%s[%s]%s %s\n", level.colorCode(), level.String(), colorReset, msg)

	// File output without color
	if l.fileLogger != nil {
		l.fileLogger.Printf("[%s] %s %s", level.String(), timestamp, msg)
	}
}

// Info logs an informational message.
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message.
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message.
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Writer returns an io.Writer that writes to the log file. Useful for piping command output.
func (l *Logger) Writer() io.Writer {
	if l.logFile != nil {
		return l.logFile
	}
	return io.Discard
}
