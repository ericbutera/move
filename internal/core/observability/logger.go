package observability

import (
	"io"
	"log/slog"
	"strings"
)

func NewLogger(service string, output io.Writer) *slog.Logger {
	if output == nil {
		output = io.Discard
	}

	return slog.New(slog.NewJSONHandler(output, nil)).With("service", service)
}

func WithRequestFields(logger *slog.Logger, requestContext RequestContext) *slog.Logger {
	fields := []any{
		"correlation_id", requestContext.CorrelationID,
		"traceparent", requestContext.Trace.TraceParent,
	}
	if traceContext, ok := ParseTraceParent(requestContext.Trace.TraceParent); ok {
		parts := strings.Split(traceContext.TraceParent, "-")
		fields = append(fields, "trace_id", parts[1], "span_id", parts[2])
	}

	return logger.With(fields...)
}
