package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

type Level int

const (
	INFO Level = iota
	WARN
	ERROR
)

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

func (l Level) colorCode() string {
	switch l {
	case INFO:
		return "\033[36m"
	case WARN:
		return "\033[33m"
	case ERROR:
		return "\033[31m"
	default:
		return "\033[0m"
	}
}

const colorReset = "\033[0m"

type Logger struct {
	fileLogger *log.Logger
	logFile    *os.File
}

func New(configDir string) (*Logger, error) {
	f, err := os.OpenFile(filepath.Join(configDir, "crafter.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	return &Logger{fileLogger: log.New(f, "", 0), logFile: f}, nil
}

func (l *Logger) Close() {
	if l.logFile != nil {
		_ = l.logFile.Close()
	}
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf(format, args...)

	fmt.Fprintf(os.Stderr, "%s[%s]%s %s\n", level.colorCode(), level.String(), colorReset, msg)

	if l.fileLogger != nil {
		l.fileLogger.Printf("[%s] %s %s", level.String(), timestamp, msg)
	}
}

func (l *Logger) Info(format string, args ...interface{}) { l.log(INFO, format, args...) }

func (l *Logger) Warn(format string, args ...interface{}) { l.log(WARN, format, args...) }

func (l *Logger) Error(format string, args ...interface{}) { l.log(ERROR, format, args...) }
