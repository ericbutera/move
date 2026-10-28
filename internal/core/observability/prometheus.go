package observability

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// PrometheusRegistry adapts domain metrics to a private Prometheus registry.
// The process prefix keeps Go's series distinct from Rust and C# series.
type PrometheusRegistry struct {
	registry *prometheus.Registry
	prefix   string
	mu       sync.Mutex
	metrics  map[string]registeredMetric
}

type registeredMetric struct {
	labelNames []string
	counter    *prometheus.CounterVec
	histogram  *prometheus.HistogramVec
	gauge      *prometheus.GaugeVec
	kind       string
}

func NewPrometheusRegistry(prefix string) *PrometheusRegistry {
	registry := prometheus.NewRegistry()
	servicePrefix := "move_" + strings.Trim(prefix, "_") + "_"
	prometheus.WrapRegistererWithPrefix(servicePrefix, registry).MustRegister(
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return &PrometheusRegistry{
		registry: registry,
		prefix:   servicePrefix,
		metrics:  make(map[string]registeredMetric),
	}
}

func (registry *PrometheusRegistry) Counter(name string) Counter {
	return prometheusCounter{registry: registry, name: name}
}

func (registry *PrometheusRegistry) Histogram(name string) Histogram {
	return prometheusHistogram{registry: registry, name: name}
}

func (registry *PrometheusRegistry) Gauge(name string) Gauge {
	return prometheusGauge{registry: registry, name: name}
}

// RegisterGaugeFunc exposes a value collected on scrape without adding labels.
func (registry *PrometheusRegistry) RegisterGaugeFunc(name, help string, value func() float64) {
	qualifiedName := registry.prefix + strings.TrimPrefix(name, "move_")
	registry.registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: qualifiedName,
		Help: help,
	}, value))
}

func (registry *PrometheusRegistry) Handler() http.Handler {
	return promhttp.HandlerFor(registry.registry, promhttp.HandlerOpts{})
}

func (registry *PrometheusRegistry) Gatherer() prometheus.Gatherer {
	return registry.registry
}

func (registry *PrometheusRegistry) metric(name string, labels Labels, kind string) registeredMetric {
	labelNames := make([]string, 0, len(labels))
	for label := range labels {
		labelNames = append(labelNames, label)
	}

	sort.Strings(labelNames)

	suffix := strings.TrimPrefix(name, "move_")
	if registry.prefix == "move_go_worker_" {
		suffix = strings.TrimPrefix(suffix, "worker_")
	}

	qualifiedName := registry.prefix + suffix

	registry.mu.Lock()
	defer registry.mu.Unlock()

	if existing, ok := registry.metrics[qualifiedName]; ok {
		if !equalStrings(existing.labelNames, labelNames) || existing.kind != kind {
			slog.Error("metric registration changed shape", "metric", qualifiedName, "labels", labelNames)

			return registeredMetric{}
		}

		return existing
	}

	metric := registeredMetric{labelNames: labelNames, kind: kind}
	switch kind {
	case "histogram":
		metric.histogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    qualifiedName,
			Help:    fmt.Sprintf("Move %s observations.", strings.TrimPrefix(name, "move_")),
			Buckets: bucketsForMetric(qualifiedName),
		}, labelNames)
		registry.registry.MustRegister(metric.histogram)
	case "gauge":
		metric.gauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: qualifiedName,
			Help: fmt.Sprintf("Move %s.", strings.TrimPrefix(name, "move_")),
		}, labelNames)
		registry.registry.MustRegister(metric.gauge)
	default:
		metric.counter = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: qualifiedName,
			Help: fmt.Sprintf("Move %s.", strings.TrimPrefix(name, "move_")),
		}, labelNames)
		registry.registry.MustRegister(metric.counter)
	}

	registry.metrics[qualifiedName] = metric

	return metric
}

func bucketsForMetric(name string) []float64 {
	switch {
	case strings.HasSuffix(name, "_queue_age_seconds"), strings.HasSuffix(name, "_processing_lag_seconds"):
		return []float64{0.1, 0.5, 1, 5, 10, 30, 60, 300, 600}
	case strings.HasSuffix(name, "_seconds"):
		return []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60}
	case strings.HasSuffix(name, "_bytes"):
		return []float64{1024, 16 << 10, 256 << 10, 1 << 20, 4 << 20, 16 << 20, 64 << 20, 256 << 20, 1 << 30}
	default:
		return prometheus.DefBuckets
	}
}

type prometheusCounter struct {
	registry *PrometheusRegistry
	name     string
}

func (counter prometheusCounter) Add(_ context.Context, value float64, labels Labels) {
	metric := counter.registry.metric(counter.name, labels, "counter")
	if metric.counter != nil {
		metric.counter.With(labelValues(metric.labelNames, labels)).Add(value)
	}
}

type prometheusHistogram struct {
	registry *PrometheusRegistry
	name     string
}

func (histogram prometheusHistogram) Observe(_ context.Context, value float64, labels Labels) {
	metric := histogram.registry.metric(histogram.name, labels, "histogram")
	if metric.histogram != nil {
		metric.histogram.With(labelValues(metric.labelNames, labels)).Observe(value)
	}
}

type prometheusGauge struct {
	registry *PrometheusRegistry
	name     string
}

func (gauge prometheusGauge) Set(_ context.Context, value float64, labels Labels) {
	metric := gauge.registry.metric(gauge.name, labels, "gauge")
	if metric.gauge != nil {
		metric.gauge.With(labelValues(metric.labelNames, labels)).Set(value)
	}
}

func labelValues(names []string, labels Labels) prometheus.Labels {
	values := make(prometheus.Labels, len(names))
	for _, name := range names {
		values[name] = labels[name]
	}

	return values
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}

	return true
}
