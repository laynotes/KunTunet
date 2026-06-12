package logging

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

type Logger interface {
	Printf(format string, v ...interface{})
}

type NopLogger struct{}

func (NopLogger) Printf(string, ...interface{}) {}

type StandardLogger struct {
	base  *log.Logger
	level Level
}

func NewStandard(level Level) *StandardLogger {
	return &StandardLogger{
		base:  log.New(os.Stderr, "", log.LstdFlags),
		level: level,
	}
}

func ParseLevel(value string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "info":
		return LevelInfo, nil
	case "debug":
		return LevelDebug, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "error":
		return LevelError, nil
	default:
		return LevelInfo, fmt.Errorf("unknown log level %q", value)
	}
}

func (l *StandardLogger) Printf(format string, v ...interface{}) {
	l.log(LevelInfo, "info", format, v...)
}

func (l *StandardLogger) Debugf(format string, v ...interface{}) {
	l.log(LevelDebug, "debug", format, v...)
}

func (l *StandardLogger) Infof(format string, v ...interface{}) {
	l.log(LevelInfo, "info", format, v...)
}

func (l *StandardLogger) Warnf(format string, v ...interface{}) {
	l.log(LevelWarn, "warn", format, v...)
}

func (l *StandardLogger) Errorf(format string, v ...interface{}) {
	l.log(LevelError, "error", format, v...)
}

func (l *StandardLogger) log(level Level, label, format string, v ...interface{}) {
	if level < l.level {
		return
	}
	l.base.Printf("level=%s "+format, append([]interface{}{label}, v...)...)
}

type leveled interface {
	Debugf(format string, v ...interface{})
	Infof(format string, v ...interface{})
	Warnf(format string, v ...interface{})
	Errorf(format string, v ...interface{})
}

func Debugf(logger Logger, format string, v ...interface{}) {
	if l, ok := logger.(leveled); ok {
		l.Debugf(format, v...)
		return
	}
	logger.Printf("level=debug "+format, v...)
}

func Infof(logger Logger, format string, v ...interface{}) {
	if l, ok := logger.(leveled); ok {
		l.Infof(format, v...)
		return
	}
	logger.Printf("level=info "+format, v...)
}

func Warnf(logger Logger, format string, v ...interface{}) {
	if l, ok := logger.(leveled); ok {
		l.Warnf(format, v...)
		return
	}
	logger.Printf("level=warn "+format, v...)
}

func Errorf(logger Logger, format string, v ...interface{}) {
	if l, ok := logger.(leveled); ok {
		l.Errorf(format, v...)
		return
	}
	logger.Printf("level=error "+format, v...)
}
