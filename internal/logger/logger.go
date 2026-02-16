package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"pgmcp/internal/config"
)

// LogLevel represents the severity of a log entry
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// parseLogLevel parses a string to a LogLevel
func parseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return DebugLevel
	case "INFO":
		return InfoLevel
	case "WARN", "WARNING":
		return WarnLevel
	case "ERROR":
		return ErrorLevel
	case "FATAL":
		return FatalLevel
	default:
		return InfoLevel
	}
}

// Logger is a simple structured logger
type Logger struct {
	mu       sync.Mutex
	level    LogLevel
	format   string // "json" or "text"
	output   io.Writer
	minLevel LogLevel
}

// New creates a new logger from configuration
func New(cfg *config.LoggingConfig) (*Logger, error) {
	output := os.Stderr
	if cfg.Output != "stdout" && cfg.Output != "stderr" && cfg.Output != "" {
		file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		output = file
	}

	return &Logger{
		level:    parseLogLevel(cfg.Level),
		format:   cfg.Format,
		output:   output,
		minLevel: parseLogLevel(cfg.Level),
	}, nil
}

// NewWithDefaults creates a logger with default settings
func NewWithDefaults() *Logger {
	return &Logger{
		level:    InfoLevel,
		format:   "json",
		output:   os.Stderr,
		minLevel: InfoLevel,
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = parseLogLevel(level)
	l.minLevel = parseLogLevel(level)
}

// log is the internal logging method
func (l *Logger) log(level LogLevel, msg string, fields map[string]interface{}) {
	if level < l.minLevel {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)

	if l.format == "json" {
		// JSON format
		logEntry := map[string]interface{}{
			"timestamp": now,
			"level":     level.String(),
			"message":   msg,
		}
		for k, v := range fields {
			logEntry[k] = v
		}
		fmt.Fprintf(l.output, "%s\n", formatJSON(logEntry))
	} else {
		// Text format
		var fieldStrs []string
		for k, v := range fields {
			fieldStrs = append(fieldStrs, fmt.Sprintf("%s=%v", k, v))
		}
		fieldsStr := ""
		if len(fieldStrs) > 0 {
			fieldsStr = " " + strings.Join(fieldStrs, " ")
		}
		fmt.Fprintf(l.output, "%s [%s] %s%s\n", now, level.String(), msg, fieldsStr)
	}

	if level == FatalLevel {
		os.Exit(1)
	}
}

// formatJSON creates a simple JSON string from a map
func formatJSON(m map[string]interface{}) string {
	var parts []string
	for k, v := range m {
		var val string
		switch vv := v.(type) {
		case string:
			val = fmt.Sprintf("\"%s\"", vv)
		case error:
			val = fmt.Sprintf("\"%s\"", vv.Error())
		default:
			val = fmt.Sprintf("%v", vv)
		}
		parts = append(parts, fmt.Sprintf("\"%s\":%s", k, val))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...map[string]interface{}) {
	f := make(map[string]interface{})
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			f[k] = v
		}
	}
	l.log(DebugLevel, msg, f)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...map[string]interface{}) {
	f := make(map[string]interface{})
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			f[k] = v
		}
	}
	l.log(InfoLevel, msg, f)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...map[string]interface{}) {
	f := make(map[string]interface{})
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			f[k] = v
		}
	}
	l.log(WarnLevel, msg, f)
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...map[string]interface{}) {
	f := make(map[string]interface{})
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			f[k] = v
		}
	}
	l.log(ErrorLevel, msg, f)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, fields ...map[string]interface{}) {
	f := make(map[string]interface{})
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			f[k] = v
		}
	}
	l.log(FatalLevel, msg, f)
}

// WithFields returns a new context with additional fields
func (l *Logger) WithFields(fields map[string]interface{}) *LoggerContext {
	return &LoggerContext{
		logger: l,
		fields: fields,
	}
}

// LoggerContext provides a fluent API for logging with persistent fields
type LoggerContext struct {
	logger *Logger
	fields map[string]interface{}
}

// Debug logs a debug message with context fields
func (lc *LoggerContext) Debug(msg string, fields ...map[string]interface{}) {
	merged := lc.mergeFields(fields...)
	lc.logger.Debug(msg, merged)
}

// Info logs an info message with context fields
func (lc *LoggerContext) Info(msg string, fields ...map[string]interface{}) {
	merged := lc.mergeFields(fields...)
	lc.logger.Info(msg, merged)
}

// Warn logs a warning message with context fields
func (lc *LoggerContext) Warn(msg string, fields ...map[string]interface{}) {
	merged := lc.mergeFields(fields...)
	lc.logger.Warn(msg, merged)
}

// Error logs an error message with context fields
func (lc *LoggerContext) Error(msg string, fields ...map[string]interface{}) {
	merged := lc.mergeFields(fields...)
	lc.logger.Error(msg, merged)
}

// Fatal logs a fatal message with context fields
func (lc *LoggerContext) Fatal(msg string, fields ...map[string]interface{}) {
	merged := lc.mergeFields(fields...)
	lc.logger.Fatal(msg, merged)
}

// mergeFields combines context fields with per-call fields
func (lc *LoggerContext) mergeFields(fields ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range lc.fields {
		result[k] = v
	}
	for _, fieldMap := range fields {
		for k, v := range fieldMap {
			result[k] = v
		}
	}
	return result
}
