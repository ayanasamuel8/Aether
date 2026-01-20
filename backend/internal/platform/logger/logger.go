package logger

import (
	"log"
	"os"
)

// Logger wraps standard logger with structured output.
type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
}

// New creates a new Logger instance.
func New() *Logger {
	return &Logger{
		infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

// Info logs an informational message.
func (l *Logger) Info(message string, args ...any) {
	l.infoLogger.Printf(message, args...)
}

// Error logs an error message.
func (l *Logger) Error(message string, args ...any) {
	l.errorLogger.Printf(message, args...)
}

// Fatal logs an error message and exits the application.
func (l *Logger) Fatal(message string, args ...any) {
	l.errorLogger.Fatalf(message, args...)
}
