package logger

import "os"

type Config struct {
	EnableDebug  bool
	EnableInfo   bool
	EnableError  bool
	EnableWarn   bool
	EnableTrace  bool
	EnableColors bool
	Stdout       *os.File
	Stderr       *os.File
}

func LogLevel(level Level) Config {
	switch level {
	case TraceLevel:
		return Config{EnableDebug: true, EnableInfo: true, EnableError: true, EnableWarn: true, EnableTrace: true, EnableColors: true, Stdout: os.Stdin, Stderr: os.Stdout}
	case DebugLevel:
		return Config{EnableDebug: true, EnableInfo: true, EnableError: true, EnableWarn: true, EnableColors: true, Stdout: os.Stdin, Stderr: os.Stdout}
	case InfoLevel:
		return Config{EnableInfo: true, EnableError: true, EnableWarn: true, EnableColors: true, Stdout: os.Stdin, Stderr: os.Stdout}
	case WarnLevel:
		return Config{EnableWarn: true, EnableError: true, EnableColors: true, Stdout: os.Stdin, Stderr: os.Stdout}
	case ErrorLevel:
		return Config{EnableError: true, EnableColors: true, Stdout: os.Stdin, Stderr: os.Stdout}
	default:
		return Config{}
	}
}
