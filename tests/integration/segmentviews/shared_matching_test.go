//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/ericbutera/move/internal/storage/ent/segmentglobaleffort"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSharedMatchingKeepsNearbyRidersAndDistantZerosWithOneGeometryRead(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 30, "a")
	other := teststorage.User(t, fixture.client)
	second := publish(t, fixture.client, other, 2, 40, "b")
	distant := fixtureRecording(other, 3, 60, "c")
	for index := range distant.Samples {
		distant.Samples[index].Latitude = new(50.0)
	}

	remote := publishValue(t, fixture.client, distant)
	definition := createDefinition(t, fixture.client, fixture.owner)
	measured, reads := countSourceReads(fixture.connection)
	repository := segments.New(measured)
	references := []activity.Reference{first, second, remote}
	durations := []*float64{new(30.0), new(40.0), nil}

	var previous []uuid.UUID

	for pass := range 2 {
		ids := []uuid.UUID{}
		for index, reference := range references {
			*reads = sourceReads{}
			require.NoError(t, repository.MatchActivity(t.Context(), reference))
			require.Equal(t, sourceReads{Samples: 1, Decisions: 1, DefinitionPoints: 1}, *reads,
				"each ride loads its observations once and its definition once for both outputs")
			ids = append(ids, assertSharedMatchingOutputs(t, fixture.client, reference, definition.ID, durations[index]))
		}

		if pass == 0 {
			previous = ids
		} else {
			require.Equal(t, previous, ids, "retries keep the same private/global effort identities")
		}
	}
}

func assertSharedMatchingOutputs(t *testing.T, client *ent.Client, reference activity.Reference, id uuid.UUID, duration *float64) uuid.UUID {
	t.Helper()

	personal, err := client.SegmentEffort.Query().Where(segmenteffort.RecordingIDEQ(reference.RecordingID), segmenteffort.SegmentIDEQ(id)).All(t.Context())
	require.NoError(t, err)
	global, err := client.SegmentGlobalEffort.Query().Where(segmentglobaleffort.RecordingIDEQ(reference.RecordingID), segmentglobaleffort.SegmentIDEQ(id)).All(t.Context())
	require.NoError(t, err)

	count := 0
	if duration != nil {
		count = 1
	}
	require.Len(t, personal, count)
	require.Len(t, global, count)

	rows, err := client.QueryContext(t.Context(), `SELECT p.effort_count,g.activity_id FROM segment_match_results p
 JOIN segment_global_matches g USING(recording_id,segment_id) WHERE recording_id=$1 AND segment_id=$2`, reference.RecordingID, id)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next(), "both completion records must exist, including a distant zero")

	var completed int

	var selected uuid.UUID
	require.NoError(t, rows.Scan(&completed, &selected))
	require.Equal(t, count, completed)
	require.Equal(t, reference.ID, selected)
	require.False(t, rows.Next())
	require.NoError(t, rows.Err())

	if duration == nil {
		return uuid.Nil
	}

	require.Equal(t, reference.UserID, personal[0].UserPid)
	require.Equal(t, reference.UserID, global[0].UserPid)
	require.Equal(t, reference.ID, personal[0].ActivityID)
	require.Equal(t, reference.ID, global[0].ActivityID)
	require.Equal(t, personal[0].ID, global[0].ID)
	require.Equal(t, duration, personal[0].DurationSeconds)
	require.Equal(t, *duration, global[0].DurationSeconds)

	return personal[0].ID
}
