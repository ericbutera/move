// Package observability supplies renderer metrics and trace-aware logging.
package observability

import (
	"context"
	"log/slog"
	"os"

	"github.com/caarlos0/env/v11"
	core "github.com/ericbutera/move/internal/core/observability"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type tracingConfig struct {
	Service     string `env:"OTEL_SERVICE_NAME" envDefault:"move-map-renderer"`
	Version     string `env:"APP_VERSION"       envDefault:"development"`
	Environment string `env:"APP_ENV"           envDefault:"development"`
}

func InitTracing(ctx context.Context) (func(context.Context) error, error) {
	config, err := env.ParseAs[tracingConfig]()
	if err != nil {
		return nil, err
	}

	slog.SetDefault(core.NewLogger(config.Service, os.Stdout).With(
		"service_version", config.Version, "environment", config.Environment))

	return core.InitTracing(ctx, config.Service, config.Version, config.Environment), nil
}

func Error(ctx context.Context, message string, err error, stage string) {
	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	slog.ErrorContext(ctx, message, traceFields(ctx, []any{"error", err.Error(), "stage", stage})...)
}

func Info(ctx context.Context, message string, fields ...any) {
	slog.InfoContext(ctx, message, traceFields(ctx, fields)...)
}

func traceFields(ctx context.Context, fields []any) []any {
	span := trace.SpanFromContext(ctx)
	if sc := span.SpanContext(); sc.IsValid() {
		fields = append(fields, "trace_id", sc.TraceID().String(), "span_id", sc.SpanID().String())
	}

	return fields
}
