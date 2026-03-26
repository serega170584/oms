package tracing

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.10.0"
	"go.opentelemetry.io/otel/trace"
)

var headersBlacklist = []string{
	"Authorization",
	"Client-Authentication",
}

func isHTTPHeaderAllowed(header string) bool {
	for _, u := range headersBlacklist {
		if strings.EqualFold(u, header) {
			return false
		}
	}

	return true
}

// InjectSpanToHTTPHeaders используется в http клиентах. Не изменять сигнатуры
// Deprecated: Use new codegen instead.
func InjectSpanToHTTPHeaders(ctx context.Context, r *http.Request) {
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(r.Header))
}

// AddHTTPClientAttrs используется в http клиентах. Не изменять сигнатуры
// Deprecated: Use new codegen instead.
func AddHTTPClientAttrs(ctx context.Context, r *http.Request, statusCode int) error {
	span := trace.SpanFromContext(ctx)

	for k, v := range r.Header {
		if isHTTPHeaderAllowed(k) {
			span.SetAttributes(attribute.StringSlice(fmt.Sprintf("http.header.%s", k), v))
		}
	}

	span.SetAttributes(semconv.HTTPClientAttributesFromHTTPRequest(r)...)

	span.SetAttributes(semconv.HTTPAttributesFromHTTPStatusCode(statusCode)...)
	span.SetStatus(semconv.SpanStatusFromHTTPStatusCode(statusCode))

	return nil
}
