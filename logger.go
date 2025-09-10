package logger

import (
	"fmt"
	"os"
)

const (
	// ANSI color codes
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	gray   = "\033[90m"
)

var colors = map[Level]string{
	TraceLevel: gray,
	DebugLevel: blue,
	InfoLevel:  green,
	WarnLevel:  yellow,
	ErrorLevel: red,
}

type logger struct {
	onPrintError func(Logger, Level, error)
	config       Config
	counter      map[Level]uint64
}

func NewLogger(onPrintError func(Logger, Level, error), conf Config) Logger {
	return &logger{
		onPrintError: onPrintError,
		config:       conf,
	}
}

func (l *logger) Trace(format string, args ...any) {
	if !l.config.EnableTrace {
		return
	}
	l.log(l.config.Stdout, TraceLevel, format, args...)
}

func (l *logger) Debug(format string, args ...any) {
	if !l.config.EnableDebug {
		return
	}
	l.log(l.config.Stdout, DebugLevel, format, args...)
}

func (l *logger) Info(format string, args ...any) {
	if !l.config.EnableInfo {
		return
	}
	l.log(l.config.Stdout, InfoLevel, format, args...)
}

func (l *logger) Warn(format string, args ...any) {
	if !l.config.EnableWarn {
		return
	}
	l.log(l.config.Stdout, WarnLevel, format, args...)
}

func (l *logger) Error(format string, args ...any) {
	if !l.config.EnableError {
		return
	}
	l.log(l.config.Stderr, ErrorLevel, format, args...)
}

// helper

func (l *logger) log(out *os.File, level Level, format string, args ...any) {
	var err error
	if l.config.EnableColors {
		var colorCode string
		if c, ok := colors[level]; ok {
			colorCode = c
		}
		_, err = fmt.Fprintf(out, "%s[%s]%s %s\n", colorCode, level, reset, fmt.Sprintf(format, args...))
	} else {
		_, err = fmt.Fprintf(out, "[%s] %s\n", level, fmt.Sprintf(format, args...))
	}
	if err != nil && l.onPrintError != nil {
		l.onPrintError(l, level, err)
	}
	l.counter[level]++
}
