package observability_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/stretchr/testify/require"
)

type activityCounter struct{ failed bool }

func (counter activityCounter) ActivityCounts(context.Context) ([]observability.ActivityCount, error) {
	if counter.failed {
		return nil, context.DeadlineExceeded
	}

	return []observability.ActivityCount{{Source: "file", Count: 12}, {Source: "strava", Count: 8}}, nil
}

func TestActivityInventory(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		registry := observability.NewPrometheusRegistry("api")
		registry.RegisterActivityCounts(activityCounter{failed: failed})
		families, err := registry.Gatherer().Gather()
		require.NoError(t, err)

		var inventory float64

		var success float64

		for _, family := range families {
			for _, metric := range family.GetMetric() {
				switch family.GetName() {
				case "move_activities":
					inventory += metric.GetGauge().GetValue()
				case "move_activity_counts_scrape_success":
					success = metric.GetGauge().GetValue()
				}
			}
		}

		if failed {
			require.Zero(t, success)
			require.Zero(t, inventory)
		} else {
			require.InDelta(t, 1.0, success, 1e-9)
			require.InDelta(t, 20.0, inventory, 1e-9)
		}
	}
}
