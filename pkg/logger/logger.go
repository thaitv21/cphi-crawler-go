package logger

import (
	"fmt"
	"log"
	"strings"
)

type Logger struct {
	level string
}

func New(level string) *Logger {
	return &Logger{level: strings.ToLower(level)}
}

func (l *Logger) Info(msg string) {
	log.Printf("[INFO]  %s", msg)
}

func (l *Logger) Infof(format string, args ...any) {
	log.Printf("[INFO]  "+format, args...)
}

func (l *Logger) Error(msg string) {
	log.Printf("[ERROR] %s", msg)
}

func (l *Logger) Errorf(format string, args ...any) {
	log.Printf("[ERROR] "+format, args...)
}

func (l *Logger) Debug(msg string) {
	if l.level == "debug" {
		log.Printf("[DEBUG] %s", msg)
	}
}

func (l *Logger) Debugf(format string, args ...any) {
	if l.level == "debug" {
		log.Printf("[DEBUG] "+fmt.Sprintf(format, args...))
	}
}
