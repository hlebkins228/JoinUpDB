package observability

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var (
	Tracing = os.Getenv("TRACING") == "true"
	Debug   = os.Getenv("DEBUG_LOGGING") == "true"
)

func Start(ctx context.Context, logger *zap.Logger) func() {
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		logger.Fatal("create OTLP exporter", zap.Error(err))
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter, sdktrace.WithBatchTimeout(time.Second)))
	otel.SetTracerProvider(provider)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := provider.Shutdown(ctx); err != nil {
			logger.Error("flush traces", zap.Error(err))
		}
	}
}

type QueryTracer struct{ Logger *zap.Logger }
type queryKey struct{}
type query struct {
	sql   string
	start time.Time
}

func (t QueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if Debug {
		ctx = context.WithValue(ctx, queryKey{}, query{data.SQL, time.Now()})
	}
	if Tracing {
		operation, _, _ := strings.Cut(strings.TrimSpace(data.SQL), " ")
		ctx, _ = otel.Tracer("postgres").Start(ctx, "postgresql "+strings.ToUpper(operation),
			trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
				attribute.String("db.system.name", "postgresql"), attribute.String("db.query.text", data.SQL)))
	}
	return ctx
}

func (t QueryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	if Debug {
		q := ctx.Value(queryKey{}).(query)
		t.Logger.Debug("query", zap.String("sql", q.sql), zap.Duration("latency", time.Since(q.start)), zap.Bool("failed", data.Err != nil))
	}
	if Tracing {
		span := trace.SpanFromContext(ctx)
		if data.Err != nil {
			span.SetStatus(codes.Error, "query failed")
		}
		span.End()
	}
}
