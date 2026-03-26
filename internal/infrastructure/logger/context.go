package logger

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

type projectLoggerKey struct{}

// NewEchoContext не рекомендуется изменять Logger без необходимости в контексте запроса
func NewEchoContext(c echo.Context, l *zap.Logger) {
	ctx := NewContext(c.Request().Context(), l)
	c.SetRequest(c.Request().WithContext(ctx))
}

func FromEchoContext(c echo.Context) *zap.Logger {
	return FromContext(c.Request().Context())
}

// NewContext не рекомендуется изменять Logger без необходимости в контексте запроса
func NewContext(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, projectLoggerKey{}, l)
}

func FromContext(ctx context.Context) *zap.Logger {
	l, ok := ctx.Value(projectLoggerKey{}).(*zap.Logger)

	if !ok {
		return zap.L()
	}

	return l
}

// OtelZapFromContext позволяет записывать логи одновременно в stdout/stderr + otel.Span
// если в ctx нет otel.Span то логи будут записывать через обычный zap.Logger
// Стоит подумать над тем, чтобы избавиться от otelzap.New и Ctx, так как они аллоцируют память в кучу
func OtelZapFromContext(ctx context.Context) otelzap.LoggerWithCtx {
	return otelzap.New(
		FromContext(ctx),
		otelzap.WithMinLevel(zap.InfoLevel),
	).Ctx(ctx)
}
