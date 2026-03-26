package pgtracer

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.18.0"
	"go.opentelemetry.io/otel/trace"
)

const sqlOperationUnknown = "UNKNOWN"

// PGXTracer имплементирует интерфейсы pgx.QueryTracer, pgx.BatchTracer, pgx.CopyFromTracer,
// pgx.PrepareTracer, pgx.ConnectTracer
type PGXTracer struct {
	Attrs []attribute.KeyValue
}

func recordError(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
}

func appendConnectionAttributes(config *pgx.ConnConfig) []trace.SpanStartOption {
	return []trace.SpanStartOption{
		trace.WithAttributes(attribute.String(string(semconv.NetPeerNameKey), config.Host)),
		trace.WithAttributes(attribute.Int(string(semconv.NetPeerPortKey), int(config.Port))),
		trace.WithAttributes(attribute.String(string(semconv.DBUserKey), config.User)),
		// необходимо для корректной группировки трейсов на стороне uptrace
		trace.WithAttributes(attribute.String(string(semconv.DBNameKey), config.Database)),
	}
}

func sqlOperationName(query string) string {
	parts := strings.Fields(query)
	if len(parts) == 0 {
		return sqlOperationUnknown
	}

	return strings.ToUpper(parts[0])
}

func (t *PGXTracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(attribute.String(string(semconv.DBOperationKey), sqlOperationName(data.SQL))),
		trace.WithAttributes(t.Attrs...),
	}

	if conn != nil {
		opts = append(opts, appendConnectionAttributes(conn.Config())...)
	}

	opts = append(opts, trace.WithAttributes(semconv.DBStatementKey.String(data.SQL)))

	spanName := "query " + sqlOperationName(data.SQL)

	ctx, _ = otel.Tracer("").Start(ctx, spanName, opts...) //nolint:spancheck // пофиксите плез

	return ctx
}

func (t *PGXTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	span := trace.SpanFromContext(ctx)

	recordError(span, data.Err)

	span.End()
}

func (t *PGXTracer) TracePrepareStart(ctx context.Context, conn *pgx.Conn, data pgx.TracePrepareStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(t.Attrs...),
	}

	if conn != nil {
		opts = append(opts, appendConnectionAttributes(conn.Config())...)
	}

	opts = append(opts, trace.WithAttributes(semconv.DBStatementKey.String(data.SQL)))

	spanName := "prepare " + sqlOperationName(data.SQL)

	ctx, _ = otel.Tracer("").Start(ctx, spanName, opts...) //nolint:spancheck // пофиксите плез

	return ctx
}

func (t *PGXTracer) TracePrepareEnd(ctx context.Context, _ *pgx.Conn, data pgx.TracePrepareEndData) {
	span := trace.SpanFromContext(ctx)
	recordError(span, data.Err)

	span.End()
}

func (t *PGXTracer) TraceConnectStart(ctx context.Context, data pgx.TraceConnectStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(semconv.DBStatementKey.String("connect")),
		trace.WithAttributes(t.Attrs...),
	}

	if data.ConnConfig != nil {
		opts = append(opts, appendConnectionAttributes(data.ConnConfig)...)
	}

	ctx, _ = otel.Tracer("").Start(ctx, "connect", opts...) //nolint:spancheck // пофиксите плез

	return ctx
}

func (t *PGXTracer) TraceConnectEnd(ctx context.Context, data pgx.TraceConnectEndData) {
	span := trace.SpanFromContext(ctx)
	recordError(span, data.Err)

	span.End()
}

func (t *PGXTracer) TraceCopyFromStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceCopyFromStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(attribute.String("db.table", data.TableName.Sanitize())),
		trace.WithAttributes(semconv.DBStatementKey.String("copy_from")),
		trace.WithAttributes(t.Attrs...),
	}

	if conn != nil {
		opts = append(opts, appendConnectionAttributes(conn.Config())...)
	}

	ctx, _ = otel.Tracer("").Start(ctx, "copy_from", opts...) //nolint:spancheck // пофиксите плез

	return ctx
}

func (t *PGXTracer) TraceCopyFromEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceCopyFromEndData) {
	span := trace.SpanFromContext(ctx)
	recordError(span, data.Err)

	span.End()
}

func (t *PGXTracer) TraceBatchStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	var size int
	if b := data.Batch; b != nil {
		size = b.Len()
	}

	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(semconv.DBStatementKey.String("batch_start")),
		trace.WithAttributes(attribute.Int("pgx.batch.size", size)),
		trace.WithAttributes(t.Attrs...),
	}

	if conn != nil {
		opts = append(opts, appendConnectionAttributes(conn.Config())...)
	}

	ctx, _ = otel.Tracer("").Start(ctx, "batch start", opts...) //nolint:spancheck // пофиксите плез

	return ctx
}

// TraceBatchQuery is called at the after each query in a batch.
func (t *PGXTracer) TraceBatchQuery(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchQueryData) {
	opts := []trace.SpanStartOption{
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemPostgreSQL),
		trace.WithAttributes(t.Attrs...),
	}

	if conn != nil {
		opts = append(opts, appendConnectionAttributes(conn.Config())...)
	}

	opts = append(opts, trace.WithAttributes(semconv.DBStatementKey.String(data.SQL)))

	spanName := "query " + sqlOperationName(data.SQL)

	_, span := otel.Tracer("").Start(ctx, spanName, opts...)
	recordError(span, data.Err)

	span.End()
}

// TraceBatchEnd is called at the end of SendBatch calls.
func (t *PGXTracer) TraceBatchEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceBatchEndData) {
	span := trace.SpanFromContext(ctx)
	recordError(span, data.Err)

	span.End()
}
