package observability

import (
	"context"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const (
	CorrelationHeader = "X-Request-ID"
	TraceparentHeader = "Traceparent"
	TracestateHeader  = "Tracestate"
)

type requestContextKey struct{}

// RequestContext contains correlation data that may safely cross process
// boundaries. It is deliberately separate from authentication state: browser
// supplied trace data is never an identity or authorization signal.
type RequestContext struct {
	CorrelationID string
	Trace         TraceContext
}

// TraceContext is the W3C trace context carried by an inbound request or an
// outbound dependency call.
type TraceContext struct {
	TraceParent string
	TraceState  string
}

func NewRequestContext(correlationID, traceparent, tracestate string) RequestContext {
	correlationID = strings.TrimSpace(correlationID)
	if !safeCorrelationID(correlationID) {
		correlationID = uuid.NewString()
	}

	trace, ok := ParseTraceParent(traceparent)
	if !ok {
		trace = NewTraceContext()
	}

	if strings.TrimSpace(tracestate) != "" {
		trace.TraceState = strings.TrimSpace(tracestate)
	}

	return RequestContext{CorrelationID: correlationID, Trace: trace}
}

func NewTraceContext() TraceContext {
	traceID := uuid.New()
	spanID := uuid.New()

	return TraceContext{
		TraceParent: "00-" + hex.EncodeToString(traceID[:]) + "-" + hex.EncodeToString(spanID[:8]) + "-01",
	}
}

func ParseTraceParent(raw string) (TraceContext, bool) {
	parts := strings.Split(strings.TrimSpace(raw), "-")
	if len(parts) != 4 || strings.ToLower(parts[0]) != "00" {
		return TraceContext{}, false
	}

	traceID := strings.ToLower(parts[1])
	spanID := strings.ToLower(parts[2])

	flags := strings.ToLower(parts[3])
	if len(traceID) != 32 || len(spanID) != 16 || len(flags) != 2 {
		return TraceContext{}, false
	}

	if !isHex(traceID) || !isHex(spanID) || !isHex(flags) || allZero(traceID) || allZero(spanID) {
		return TraceContext{}, false
	}

	return TraceContext{TraceParent: "00-" + traceID + "-" + spanID + "-" + flags}, true
}

func WithRequestContext(ctx context.Context, requestContext RequestContext) context.Context {
	return context.WithValue(ctx, requestContextKey{}, requestContext)
}

func FromContext(ctx context.Context) (RequestContext, bool) {
	requestContext, ok := ctx.Value(requestContextKey{}).(RequestContext)

	return requestContext, ok
}

// Inject copies correlation and W3C trace context into an outbound request.
func Inject(ctx context.Context, headers http.Header) {
	requestContext, ok := FromContext(ctx)
	if !ok {
		return
	}

	if requestContext.CorrelationID != "" {
		headers.Set(CorrelationHeader, requestContext.CorrelationID)
	}

	if requestContext.Trace.TraceParent != "" {
		headers.Set(TraceparentHeader, requestContext.Trace.TraceParent)
	}

	if requestContext.Trace.TraceState != "" {
		headers.Set(TracestateHeader, requestContext.Trace.TraceState)
	}
}

func isHex(value string) bool {
	_, err := hex.DecodeString(value)

	return err == nil
}

func allZero(value string) bool {
	return strings.Trim(value, "0") == ""
}

func safeCorrelationID(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return false
		}
	}

	return true
}
