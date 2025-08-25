package logger

import (
	"log"
	"os"
	"strings"
	"sync"
)

// Logger is a simple logger interface
type Logger interface {
	Debug(message string)
	Info(message string)
	Error(message string)
	Warning(message string)
}

// SimpleLogger is a simple implementation of Logger
type SimpleLogger struct {
	debugLogger   *log.Logger
	infoLogger    *log.Logger
	errorLogger   *log.Logger
	warningLogger *log.Logger
	isDebug       bool
}

var instance *SimpleLogger
var once sync.Once

// GetLogger returns a singleton instance of SimpleLogger
func GetLogger() Logger {
	once.Do(func() {
		instance = &SimpleLogger{}
		instance.init()
	})
	return instance
}

// Initialize the logger
func (l *SimpleLogger) init() {
	// Set up the loggers
	l.debugLogger = log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime)
	l.infoLogger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
	l.errorLogger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime)
	l.warningLogger = log.New(os.Stderr, "WARNING: ", log.Ldate|log.Ltime)

	// Check if debug mode is enabled
	l.isDebug = strings.ToUpper(os.Getenv("LOG_LEVEL")) == "DEBUG"
}

// Debug logs a debug message
func (l *SimpleLogger) Debug(message string) {
	if l.isDebug {
		l.debugLogger.Println(message)
	}
}

// Info logs an info message
func (l *SimpleLogger) Info(message string) {
	l.infoLogger.Println(message)
}

// Warning logs a warning message
func (l *SimpleLogger) Warning(message string) {
	l.warningLogger.Println(message)
}

// Error logs an error message
func (l *SimpleLogger) Error(message string) {
	l.errorLogger.Println(message)
}
