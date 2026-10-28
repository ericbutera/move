package observability

import "context"

// Labels are intentionally string-valued so metric implementations can apply
// stable, low-cardinality labels without exposing domain payloads.
type Labels map[string]string

type Counter interface {
	Add(context.Context, float64, Labels)
}

type Histogram interface {
	Observe(context.Context, float64, Labels)
}

type Gauge interface {
	Set(context.Context, float64, Labels)
}

// Registry is the shared metrics boundary. API and worker code depend on this
// contract; the concrete Prometheus/OpenTelemetry adapter can be introduced
// without moving metric calls into domain or HTTP-specific packages.
type Registry interface {
	Counter(name string) Counter
	Histogram(name string) Histogram
	Gauge(name string) Gauge
}

type NoopRegistry struct{}

func (NoopRegistry) Counter(string) Counter                    { return noopCounter{} }
func (NoopRegistry) Histogram(string) Histogram                { return noopHistogram{} }
func (NoopRegistry) Gauge(string) Gauge                        { return noopGauge{} }
func (noopCounter) Add(context.Context, float64, Labels)       {}
func (noopHistogram) Observe(context.Context, float64, Labels) {}
func (noopGauge) Set(context.Context, float64, Labels)         {}

type (
	noopCounter   struct{}
	noopHistogram struct{}
	noopGauge     struct{}
)
