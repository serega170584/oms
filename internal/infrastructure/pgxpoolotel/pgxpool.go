package pgxpoolotel

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"oms_project/internal/infrastructure/pgtracer"
)

// Attr атрибут, который будет добавлен в лейблы метрик и атрибуты трассировщика
type Attr struct {
	Name  string
	Value string
}

// New обертка для создания pgxpool, настраивает трассировщика транзакций и регистрирует сборщика метрик.
func New(ctx context.Context, config *pgxpool.Config, attrs ...Attr) (*pgxpool.Pool, error) {
	baseOtelAttrs := []attribute.KeyValue{
		semconv.DBSystemPostgreSQL,
		semconv.DBNameKey.String(config.ConnConfig.Database),
	}
	otelAttrs := append(baseOtelAttrs, toOtelAttrs(attrs)...)

	if config.ConnConfig.Tracer == nil {
		config.ConnConfig.Tracer = &pgtracer.PGXTracer{
			Attrs: otelAttrs,
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	// Проверка подключения к базе, так как pgxpool не проверяет подключение при создании пула
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	if err := registerDBStatsMetrics(pool, otelAttrs...); err != nil {
		return nil, err
	}

	return pool, nil
}

func toOtelAttrs(attrs []Attr) []attribute.KeyValue {
	otelAttrs := make([]attribute.KeyValue, 0, len(attrs))
	for _, attr := range attrs {
		otelAttrs = append(otelAttrs, attribute.KeyValue{
			Key:   attribute.Key(attr.Name),
			Value: attribute.StringValue(attr.Value),
		})
	}
	return otelAttrs
}
