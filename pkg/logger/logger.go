package logger

import (
	"context"

	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger defines the interface for logging
type Logger interface {
	Debug(ctx context.Context, msg string, fields ...Field)
	Info(ctx context.Context, msg string, fields ...Field)
	Warn(ctx context.Context, msg string, fields ...Field)
	Error(ctx context.Context, msg string, fields ...Field)
	Fatal(ctx context.Context, msg string, fields ...Field)
	Close() error
	WithFields(fields ...Field) Logger
}

// Field represents a key-value pair for structured logging
type Field struct {
	Key   string
	Value interface{}
}

// Config contains configuration for the logger
type Config struct {
	Level  string
	Format string
}

type zapLogger struct {
	logger *zap.Logger
	fields []Field
}

// New returns a new logger instance
func New(config Config) (Logger, error) {
	level := zapcore.InfoLevel
	switch config.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	encoderConfig := zapcore.EncoderConfig{
		MessageKey:     "message",
		LevelKey:       "level",
		TimeKey:        "time",
		NameKey:        "logger",
		CallerKey:      "caller",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var encoder zapcore.Encoder
	if config.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	core := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout)),
		level,
	)

	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	return &zapLogger{logger: logger}, nil
}

func (l *zapLogger) Debug(ctx context.Context, msg string, fields ...Field) {
	l.log(zap.DebugLevel, msg, fields...)
}

func (l *zapLogger) Info(ctx context.Context, msg string, fields ...Field) {
	l.log(zap.InfoLevel, msg, fields...)
}

func (l *zapLogger) Warn(ctx context.Context, msg string, fields ...Field) {
	l.log(zap.WarnLevel, msg, fields...)
}

func (l *zapLogger) Error(ctx context.Context, msg string, fields ...Field) {
	l.log(zap.ErrorLevel, msg, fields...)
}

func (l *zapLogger) Fatal(ctx context.Context, msg string, fields ...Field) {
	l.log(zap.FatalLevel, msg, fields...)
}

func (l *zapLogger) WithFields(fields ...Field) Logger {
	return &zapLogger{
		logger: l.logger,
		fields: append(l.fields, fields...),
	}
}

func (l *zapLogger) log(level zapcore.Level, msg string, fields ...Field) {
	if !l.logger.Core().Enabled(level) {
		return
	}

	// Combine all fields
	allFields := make([]zap.Field, 0, len(l.fields)+len(fields))

	// Add logger fields
	for _, field := range l.fields {
		allFields = append(allFields, zap.Any(field.Key, field.Value))
	}

	// Add message fields
	for _, field := range fields {
		allFields = append(allFields, zap.Any(field.Key, field.Value))
	}

	switch level {
	case zap.DebugLevel:
		l.logger.Debug(msg, allFields...)
	case zap.InfoLevel:
		l.logger.Info(msg, allFields...)
	case zap.WarnLevel:
		l.logger.Warn(msg, allFields...)
	case zap.ErrorLevel:
		l.logger.Error(msg, allFields...)
	case zap.FatalLevel:
		l.logger.Fatal(msg, allFields...)
	default:
		l.logger.Info(msg, allFields...)
	}
}

func (l *zapLogger) Close() error {
	return l.logger.Sync()
}
