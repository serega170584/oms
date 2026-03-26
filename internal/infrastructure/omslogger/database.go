package omslogger

import (
	"context"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap/zapcore"
	"oms_project/internal/infrastructure/logger"
)

type dbLogger struct {
	loggerCtx otelzap.LoggerWithCtx
}

func InitDBLogger(ctx context.Context) *dbLogger {
	lCtx := otelzap.New(
		logger.FromContext(ctx),
		otelzap.WithMinLevel(zapcore.DebugLevel),
	).Ctx(ctx)

	return &dbLogger{
		loggerCtx: lCtx,
	}
}

func (dbl *dbLogger) Printf(format string, v ...any) {
	dbl.loggerCtx.Debug(fmt.Sprintf(format, v...))
}
