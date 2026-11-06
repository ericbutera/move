//go:build integration

package tenancy_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type tenantActivity struct {
	source    activity.Import
	reference activity.Reference
}

type tenantPair struct {
	client      *ent.Client
	left, right tenantActivity
}

func newTenantPair(t *testing.T) tenantPair {
	t.Helper()
	client := teststorage.Client(t)
	left, right := teststorage.User(t, client), teststorage.User(t, client)
	return tenantPair{client: client, left: saveTenantActivity(t, client, left, 1), right: saveTenantActivity(t, client, right, 1)}
}

// Identical source hashes and coordinates deliberately exercise owner-qualified identities.
func saveTenantActivity(t *testing.T, client *ent.Client, owner uuid.UUID, sequence int) tenantActivity {
	t.Helper()
	source := activity.Import{UserID: owner, SHA256: fmt.Sprintf("%064x", sequence), RawActivity: "file:///tenant-fixture.gpx", OriginalFilename: "ride.gpx"}
	return publishTenantActivity(t, client, source)
}

func publishTenantActivity(t *testing.T, client *ent.Client, source activity.Import) tenantActivity {
	t.Helper()
	value := recording.New(source)
	start := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
	value.Summary = activity.Summary{
		Title: "Private ride", Sport: activity.SportMountainBike, StartedAt: &start,
		Context: activity.Context{Outdoor: new(true)}, Metrics: activity.Metrics{Moving: new(3600.0), AverageHeartRate: new(150.0), MaxHeartRate: new(200.0)},
	}
	for index := range 4 {
		instant := start.Add(time.Duration(index) * 10 * time.Second)
		value.Samples = append(value.Samples, activity.Sample{Time: &instant, Latitude: new(40.0), Longitude: new(float64(index) * 0.0004), Distance: new(float64(index) * 34.1)})
	}
	saved, reference := teststorage.CompleteRecording(t, recordings.New(client), value)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))
	return tenantActivity{source: source, reference: reference}
}
