package api

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/api/routes"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func observabilityMiddleware(logger *slog.Logger, metrics observability.Registry) echo.MiddlewareFunc {
	if logger == nil {
		logger = slog.Default()
	}

	if metrics == nil {
		metrics = observability.NoopRegistry{}
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			return observeRequest(ctx.Request(), ctx, next, logger, metrics)
		}
	}
}

func observeRequest(
	request *http.Request,
	ctx *echo.Context,
	next echo.HandlerFunc,
	logger *slog.Logger,
	metrics observability.Registry,
) error {
	if request.URL.Path == metricsRoute {
		return next(ctx)
	}

	requestContext := observability.NewRequestContext(request.Header.Get(observability.CorrelationHeader), "", "")
	if ctx.Path() == apiPrefix+routes.HealthRoute || ctx.Path() == apiPrefix+routes.ReadinessRoute {
		ctx.SetRequest(request.WithContext(observability.WithRequestContext(request.Context(), requestContext)))
		ctx.Response().Header().Set(observability.CorrelationHeader, requestContext.CorrelationID)

		return next(ctx)
	}

	started := time.Now()

	route := ctx.Path()
	if route == "" {
		route = "/unmatched"
	}

	spanContext, span := requestTrace(request.Context(), request, route)
	requestContext.Trace = observability.TraceContextFromContext(spanContext)
	spanContext = observability.WithRequestContext(spanContext, requestContext)
	request = request.WithContext(spanContext)
	ctx.SetRequest(request)
	ctx.Response().Header().Set(observability.CorrelationHeader, requestContext.CorrelationID)

	err := problem.HTTPError(next(ctx))

	_, status := echo.ResolveResponseStatus(ctx.Response(), err)

	observability.EndServerSpan(span, status, err)

	labels := observability.Labels{
		"method": boundedHTTPMethod(request.Method), "route": route, "status_code": strconv.Itoa(status),
		"status_class": strconv.Itoa(status/100) + "xx",
	}
	metrics.Counter("move_http_requests_total").Add(spanContext, 1, labels)
	metrics.Histogram("move_http_request_duration_seconds").Observe(
		spanContext, time.Since(started).Seconds(), labels,
	)

	requestLogger := observability.WithRequestFields(logger, requestContext)
	logHTTPResult(requestLogger, err,
		"method", request.Method, "path", request.URL.Path, "route", ctx.Path(),
		"status", status, "duration_ms", time.Since(started).Milliseconds(),
	)

	return err
}

func boundedHTTPMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

func requestTrace(ctx context.Context, request *http.Request, route string) (context.Context, trace.Span) {
	return observability.StartServerSpan(ctx, request.Header,
		request.Method+" "+route,
		attribute.String("http.request.method", request.Method),
		attribute.String("http.route", route),
	)
}

func logHTTPResult(logger *slog.Logger, err error, args ...any) {
	if err != nil {
		logger.Error("http request failed", append(args, "error", err)...)

		return
	}

	logger.Info("http request", args...)
}
