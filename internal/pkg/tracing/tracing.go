// Package tracing: пакет для работы с OpenTelemetry.
package tracing

import (
	"context"

	"oms_project/internal/pkg/motel"
)

const (
	defaultTraceRatio = 1
)

type tracerOptions struct {
	// OTLP Exporter; example: 10.1.30.53:4317
	Endpoint string
	// example: auth-v2
	ServiceName string
	// example: dev
	Environment string
	// example: 0.55
	TraceIDRatio float64
}

type ProjectTracerOption interface {
	apply(cfg *tracerOptions)
}

type traceProviderOptionFunc func(*tracerOptions)

func (fn traceProviderOptionFunc) apply(cfg *tracerOptions) {
	fn(cfg)
}

// WithEndpoint добавляет опцию адреса OTLP экспортера.
// Deprecated: Use motel package instead.
func WithEndpoint(endpoint string) ProjectTracerOption {
	return traceProviderOptionFunc(func(cfg *tracerOptions) {
		cfg.Endpoint = endpoint
	})
}

// WithServiceName добавляет опцию имени сервиса.
// Deprecated: Use motel package instead.
func WithServiceName(name string) ProjectTracerOption {
	return traceProviderOptionFunc(func(cfg *tracerOptions) {
		cfg.ServiceName = name
	})
}

// WithEnvironment добавляет опцию окружения.
// Deprecated: Use motel package instead.
func WithEnvironment(env string) ProjectTracerOption {
	return traceProviderOptionFunc(func(cfg *tracerOptions) {
		cfg.Environment = env
	})
}

// WithRatio (см документацию otel/sdk/trace.TraceIDRatioBased)
// Deprecated: Use motel package instead.
func WithRatio(ratio float64) ProjectTracerOption {
	return traceProviderOptionFunc(func(cfg *tracerOptions) {
		cfg.TraceIDRatio = ratio
	})
}

// NewOpentelemetry инициализирует OpenTelemetry трассировку.
// Deprecated: Use motel package instead.
func NewOpentelemetry(ctx context.Context, opts ...ProjectTracerOption) (func(context.Context) error, error) {
	options := tracerOptions{
		Endpoint:     "",
		ServiceName:  "",
		Environment:  "",
		TraceIDRatio: defaultTraceRatio,
	}

	for _, opt := range opts {
		opt.apply(&options)
	}

	return motel.InitOpentelemetryTracing(ctx,
		motel.TracingClientConfig{
			Endpoint:    options.Endpoint,
			ServiceName: options.ServiceName,
			Environment: options.Environment,
		},
		motel.WithTracingRatio(options.TraceIDRatio),
	)
}

// GetTraceID извлекает TraceID из контекста.
// Deprecated: Use motel package instead.
func GetTraceID(ctx context.Context) string {
	return motel.GetTraceID(ctx)
}
