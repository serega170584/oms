package omslogger

import (
	"context"
	"os"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"oms_project/internal/infrastructure/logger"
)

var (
	pid                = os.Getpid()
	hostname, _        = os.Hostname()
	defaultLoggerLevel = zapcore.InfoLevel
)

type LogConfig struct {
	LogLevel string
	Version  string
	Service  string
	Team     string
}

func New(cfg *LogConfig) *zap.Logger {
	encoder := zapcore.NewJSONEncoder(newEncoderConfig())

	levelLogger := getLogLevel(cfg.LogLevel)

	enabler := zap.NewAtomicLevelAt(levelLogger)
	defaultLoggerLevel = levelLogger

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.Lock(os.Stdout), enabler),
	)

	return zap.
		New(core).
		WithOptions(
			zap.WithCaller(true),
		).
		With(
			zap.String("version", cfg.Version),
			zap.String("host", hostname),
			zap.String("service", cfg.Service),
			zap.String("team", cfg.Team),
			zap.Int("pid", pid),
		)
}

func newEncoderConfig() zapcore.EncoderConfig {
	config := zap.NewProductionEncoderConfig()
	config.TimeKey = "time"
	config.NameKey = "mgs"

	config.EncodeTime = func(t time.Time, encoder zapcore.PrimitiveArrayEncoder) {
		encoder.AppendString(t.Format(time.RFC3339))
	}

	return config
}

func getLogLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.DebugLevel
	}
}

func OtelZapLoggerFromContext(ctx context.Context) otelzap.LoggerWithCtx {
	return otelzap.New(
		logger.FromContext(ctx),
		otelzap.WithMinLevel(defaultLoggerLevel),
	).Ctx(ctx)
}
