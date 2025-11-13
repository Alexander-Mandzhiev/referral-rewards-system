package logger

import (
	"context"
	"fmt"
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func Init(ctx context.Context, opts ...Option) error {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	initOnce.Do(func() {
		initLogger(ctx, cfg)
	})

	if globalLogger == nil {
		return fmt.Errorf("logger init failed")
	}

	return nil
}

func InitDefault() error {
	initOnce.Do(func() {
		initLogger(context.Background(), defaultConfig())
	})

	if globalLogger == nil {
		return fmt.Errorf("logger init failed")
	}

	return nil
}

func initLogger(ctx context.Context, cfg *Config) {
	level = zap.NewAtomicLevelAt(parseLevel(cfg.level))

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var encoder zapcore.Encoder
	if cfg.asJSON {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	core := zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level)
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	globalLogger = &logger{zapLogger: zapLogger}
}

func Reinit(ctx context.Context, opts ...Option) error {
	resetGlobalState()
	initOnce = sync.Once{}
	return Init(ctx, opts...)
}

func resetGlobalState() {
	globalLogger = nil
	level = zap.AtomicLevel{}
}

func parseLevel(levelStr string) zapcore.Level {
	switch levelStr {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}
