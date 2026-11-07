package observability

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type ActivityCount struct {
	Source string
	Count  int
}

type ActivityCounter interface {
	ActivityCounts(context.Context) ([]ActivityCount, error)
}

type activityCounts struct {
	source  ActivityCounter
	count   *prometheus.Desc
	success *prometheus.Desc
}

func (registry *PrometheusRegistry) RegisterActivityCounts(source ActivityCounter) {
	registry.registry.MustRegister(&activityCounts{
		source:  source,
		count:   prometheus.NewDesc("move_activities", "Current saved activities, excluding deleted activities.", []string{"source"}, nil),
		success: prometheus.NewDesc("move_activity_counts_scrape_success", "Whether the activity inventory query succeeded.", nil, nil),
	})
}

func (counts *activityCounts) Describe(output chan<- *prometheus.Desc) {
	output <- counts.count

	output <- counts.success
}

func (counts *activityCounts) Collect(output chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	rows, err := counts.source.ActivityCounts(ctx)
	if err != nil {
		output <- prometheus.MustNewConstMetric(counts.success, prometheus.GaugeValue, 0)

		return
	}

	output <- prometheus.MustNewConstMetric(counts.success, prometheus.GaugeValue, 1)

	values := map[string]float64{"file": 0, "strava": 0, "garmin": 0, "other": 0}

	for _, row := range rows {
		source := row.Source
		if _, known := values[source]; !known {
			source = "other"
		}

		values[source] += float64(row.Count)
	}

	for source, count := range values {
		output <- prometheus.MustNewConstMetric(counts.count, prometheus.GaugeValue, count, source)
	}
}
