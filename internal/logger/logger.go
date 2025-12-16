package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Logger provides structured logging functionality
type Logger struct {
	level  string
	logger *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(level string) *Logger {
	return &Logger{
		level:  strings.ToUpper(level),
		logger: log.New(os.Stdout, "", 0),
	}
}

// formatMessage formats a log message with timestamp and level
func (l *Logger) formatMessage(level, format string, args ...interface{}) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	return fmt.Sprintf("[%s] [%s] %s", timestamp, level, message)
}

// shouldLog checks if a message at the given level should be logged
func (l *Logger) shouldLog(level string) bool {
	levels := map[string]int{
		"DEBUG": 0,
		"INFO":  1,
		"WARN":  2,
		"ERROR": 3,
		"FATAL": 4,
	}

	currentLevel, exists := levels[l.level]
	if !exists {
		currentLevel = 1 // Default to INFO
	}

	msgLevel, exists := levels[level]
	if !exists {
		return true
	}

	return msgLevel >= currentLevel
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.shouldLog("DEBUG") {
		l.logger.Println(l.formatMessage("DEBUG", format, args...))
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	if l.shouldLog("INFO") {
		l.logger.Println(l.formatMessage("INFO", format, args...))
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	if l.shouldLog("WARN") {
		l.logger.Println(l.formatMessage("WARN", format, args...))
	}
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	if l.shouldLog("ERROR") {
		l.logger.Println(l.formatMessage("ERROR", format, args...))
	}
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.logger.Fatalln(l.formatMessage("FATAL", format, args...))
}

