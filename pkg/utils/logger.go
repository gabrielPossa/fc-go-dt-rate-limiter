package utils

import (
	"fmt"
	"log"
	"os"
	"sync"
)

var (
	logger     LOGGER
	onceLogger sync.Once
)

type LOGGER interface {
	Success(msg string)
	Successf(format string, v ...interface{})
	Info(msg string)
	Infof(format string, v ...interface{})
	Warn(msg string)
	Warnf(format string, v ...interface{})
	Error(msg string)
	Errorf(format string, v ...interface{})
	Debug(msg string)
	Debugf(format string, v ...interface{})
}

// Logger defines a simple structured logger.
type Logger struct {
	SuccessLogger *log.Logger
	InfoLogger    *log.Logger
	ErrorLogger   *log.Logger
	WarnLogger    *log.Logger
	DebugLogger   *log.Logger
	debug         bool
}

// Success logs success messages.
func (l *Logger) Success(msg string) {
	_ = l.SuccessLogger.Output(2, fmt.Sprintln(msg))
}

// Successf logs formatted success messages.
func (l *Logger) Successf(format string, v ...interface{}) {
	_ = l.SuccessLogger.Output(2, fmt.Sprintf(format, v...))
}

// Info logs informational messages.
func (l *Logger) Info(msg string) {
	_ = l.InfoLogger.Output(2, fmt.Sprintln(msg))
}

// Infof logs formatted informational messages.
func (l *Logger) Infof(format string, v ...interface{}) {
	_ = l.InfoLogger.Output(2, fmt.Sprintf(format, v...))
}

// Warn logs warning messages.
func (l *Logger) Warn(msg string) {
	_ = l.WarnLogger.Output(2, fmt.Sprintln(msg))
}

// Warnf logs formatted warning messages.
func (l *Logger) Warnf(format string, v ...interface{}) {
	_ = l.WarnLogger.Output(2, fmt.Sprintf(format, v...))
}

// Error logs error messages.
func (l *Logger) Error(msg string) {
	_ = l.ErrorLogger.Output(2, fmt.Sprintln(msg))
}

// Errorf logs formatted error messages.
func (l *Logger) Errorf(format string, v ...interface{}) {
	_ = l.ErrorLogger.Output(2, fmt.Sprintf(format, v...))
}

// Debug logs debug messages.
func (l *Logger) Debug(msg string) {
	if l.debug {
		_ = l.DebugLogger.Output(2, fmt.Sprintln(msg))
	}
}

// Debugf logs formatted debug messages.
func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.debug {
		_ = l.DebugLogger.Output(2, fmt.Sprintf(format, v...))
	}
}

// NewLogger creates a new instance of Logger.
func NewLogger(debug bool) *Logger {
	return &Logger{
		SuccessLogger: log.New(os.Stdout, "[SUCCESS]: ", log.LstdFlags|log.Lshortfile),
		InfoLogger:    log.New(os.Stdout, "[INFO]: ", log.LstdFlags|log.Lshortfile),
		ErrorLogger:   log.New(os.Stderr, "[ERROR]: ", log.LstdFlags|log.Lshortfile),
		WarnLogger:    log.New(os.Stderr, "[WARN]: ", log.LstdFlags|log.Lshortfile),
		DebugLogger:   log.New(os.Stdout, "[DEBUG] ", log.LstdFlags|log.Lshortfile),
		debug:         debug,
	}
}

func GetLogger() LOGGER {
	onceLogger.Do(func() {
		logger = NewLogger(GetBoolEnv("DEBUG", false))
	})
	return logger
}
