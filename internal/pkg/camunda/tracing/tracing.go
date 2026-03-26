package tracing

import (
	"context"
	"oms_project/internal/infrastructure/logger"
	"oms_project/internal/pkg/tracing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var (
	CamundaTracer        = otel.Tracer("camunda")
	CamundaHandlerTracer = otel.Tracer("camunda handler")
)

// ContextWithTrace Обогащает контекст логгером, с трейсером
//
//nolint:spancheck
func ContextWithTrace(
	ctx context.Context,
	tr trace.Tracer,
	tracerName string,
	opts ...trace.SpanStartOption,
) (context.Context, trace.Span) {
	traceCtx, span := tr.Start(ctx, tracerName, opts...)

	traceCtx = logger.NewContext(
		traceCtx,
		logger.FromContext(ctx).With(zap.String("trace_id", tracing.GetTraceID(traceCtx))),
	)

	return traceCtx, span
}

func CamundaSpanAttributes(orderID string) []trace.SpanStartOption {
	return []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.MessagingSystem("camunda"), attribute.String("orderID", orderID)),
	}
}

func SetStatus(otelSpan trace.Span, err error) {
	if err != nil {
		otelSpan.RecordError(err)
		otelSpan.SetStatus(codes.Error, err.Error())

		return
	}

	otelSpan.SetStatus(codes.Ok, "")
}
