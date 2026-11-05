//go:build integration

package segmentviews_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMixedSessionMatchingKeepsOnlyPhysicalCyclingTraversal(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	definition := createDefinition(t, client, owner)
	reference := publishValue(t, client, mixedSessionValue(owner))
	require.NoError(t, segments.New(client).MatchDefinition(t.Context(), reference, definition.ID))
	page, err := segmentviews.New(client).Efforts(t.Context(), owner, models.SegmentEffortsRequest{ID: definition.ID, Page: 1, Sort: "recent"})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 1)
	require.Equal(t, new(30.0), page.Efforts[0].DurationSeconds)
}

func TestMixedSessionHeatmapContainsOnlyEligibleSavedRouteParts(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	reference := publishValue(t, client, mixedSessionValue(owner))
	require.NoError(t, heatmaps.New(client).Prepare(t.Context(), reference))
	rows, err := client.QueryContext(t.Context(), "SELECT eligible,ST_NPoints(route),ST_NumGeometries(route) FROM heatmap_contributions WHERE activity_id=$1", reference.ID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var eligible bool
	var points, parts int
	require.NoError(t, rows.Scan(&eligible, &points, &parts))
	require.True(t, eligible)
	require.Equal(t, []int{4, 1}, []int{points, parts})
	require.NoError(t, rows.Err())
}

func mixedSessionValue(owner uuid.UUID) activity.Recording {
	value := fixtureRecording(owner, 1, 30, "a")
	second := append([]activity.Sample(nil), value.Samples...)
	for i := range second {
		second[i].Time = new(second[i].Time.Add(time.Minute))
	}
	second[0].Break = true
	value.Samples = append(value.Samples, second...)
	value.Summary.Sport = activity.SportMultisport
	value.Sessions = []activity.Session{
		{Sport: "cycling", NormalizedSport: activity.SportRide, StartedAt: value.Samples[0].Time, EndedAt: value.Samples[3].Time, SampleCount: 4, Metrics: activity.Metrics{Elapsed: new(30.0), Provenance: map[string]string{}}},
		{Sport: "running", NormalizedSport: activity.SportRun, StartedAt: value.Samples[4].Time, EndedAt: value.Samples[7].Time, FirstSample: 4, SampleCount: 4, Metrics: activity.Metrics{Elapsed: new(30.0), Provenance: map[string]string{}}},
	}
	return value
}
