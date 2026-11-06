//go:build integration

package segmentviews_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type segmentHistory struct {
	connection *database.Connection
	client     *ent.Client
	owner      uuid.UUID
}

func newSegmentHistory(t *testing.T) segmentHistory {
	t.Helper()

	connection := teststorage.Connection(t)
	client := connection.Client

	return segmentHistory{connection: connection, client: client, owner: teststorage.User(t, client)}
}

func (fixture segmentHistory) record(t *testing.T, day int, duration float64, hash string) activity.Reference {
	t.Helper()

	return publish(t, fixture.client, fixture.owner, day, duration, hash)
}

func (fixture segmentHistory) segment(t *testing.T, hash string, references ...activity.Reference) uuid.UUID {
	t.Helper()

	definition := createDefinitionWithHash(t, fixture.client, fixture.owner, hash)
	views := segmentviews.New(fixture.client)

	for _, reference := range references {
		require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), reference, definition.ID))
		require.NoError(t, views.CreateEffortViews(t.Context(), reference, definition.ID))
	}

	fixture.refresh(t, definition.ID)
	require.Len(t, fixture.efforts(t, definition.ID), len(references))

	return definition.ID
}

func (fixture segmentHistory) refresh(t *testing.T, id uuid.UUID) {
	t.Helper()

	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateStandings(t.Context(), fixture.owner, id))
	require.NoError(t, views.CreateAchievements(t.Context(), fixture.owner, id))
}

func (fixture segmentHistory) efforts(t *testing.T, id uuid.UUID) []segment.Attempt {
	t.Helper()

	page, err := segmentviews.New(fixture.client).Efforts(t.Context(), fixture.owner,
		models.SegmentEffortsRequest{ID: id, Page: 1, Sort: "fastest"})
	require.NoError(t, err)

	return page.Efforts
}

func requireSingleEffort(t *testing.T, efforts []segment.Attempt,
	reference activity.Reference, rank int, award *string,
) {
	t.Helper()

	require.Len(t, efforts, 1)
	require.Equal(t, reference.ID, efforts[0].ActivityID)
	require.Equal(t, &rank, efforts[0].Rank)
	require.Equal(t, award, efforts[0].Award)
}

func mutateSource(t *testing.T, client *ent.Client, reference activity.Reference, operation string) {
	t.Helper()

	repository := activities.NewRepository(client)
	stored := recordings.New(client)
	original := selectedRecording(t, client, reference)

	switch operation {
	case "delete":
		require.NoError(t, repository.Delete(t.Context(), reference.UserID, reference.ID))
	case "sport":
		_, err := repository.Update(t.Context(), reference.UserID, models.UpdateActivityRequest{
			ID: reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportWalk))},
		})
		require.NoError(t, err)
	case "replace":
		replacement := original
		replacement.SnapshotID = uuid.New()
		replacement.Summary.Title = "Reprocessed fixture"
		value, next := teststorage.CompleteRecording(t, stored, replacement)
		require.NoError(t, repository.Replace(t.Context(), value, next, reference))
	default:
		t.Fatalf("unsupported fixture mutation: %s", operation)
	}

	teststorage.RequireRetainedRecording(t, stored, original, reference)
	requireClearedRecording(t, client, reference.RecordingID)
}

func selectedRecording(t *testing.T, client *ent.Client, reference activity.Reference) activity.Recording {
	t.Helper()

	replacement, err := activities.NewRepository(client).ReplacementSource(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	original, verified, err := recordings.New(client).Read(t.Context(), replacement.Source, reference.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, reference, verified)

	return original
}

func requireClearedRecording(t *testing.T, client *ent.Client, id uuid.UUID) {
	t.Helper()

	rows, err := client.QueryContext(t.Context(), `SELECT
 (SELECT count(*) FROM segment_match_results WHERE recording_id=$1),
 (SELECT count(*) FROM segment_efforts WHERE recording_id=$1),
 (SELECT count(*) FROM segment_awards WHERE recording_id=$1),
 (SELECT count(*) FROM activity_achievements WHERE recording_id=$1),
 (SELECT count(*) FROM recording_match_summaries WHERE recording_id=$1)`, id)
	require.NoError(t, err)

	defer func() { require.NoError(t, rows.Close()) }()

	require.True(t, rows.Next())

	var matches, efforts, awards, achievements, readiness int

	require.NoError(t, rows.Scan(&matches, &efforts, &awards, &achievements, &readiness))
	require.NoError(t, rows.Err())
	require.Zero(t, matches)
	require.Zero(t, awards)
	require.Zero(t, achievements)
	require.Zero(t, readiness)
	require.Zero(t, efforts, "foreign keys also remove the recording's views, points, standings and awards")
}

// Keep these locks on another connection until the test ends, including during deletion.
func holdSegmentResultLocks(t *testing.T, client *ent.Client, definition, effort uuid.UUID) {
	t.Helper()

	locked, err := client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, locked.Rollback()) })

	_, err = locked.ExecContext(t.Context(), "SELECT id FROM segments WHERE id=$1 FOR UPDATE", definition)
	require.NoError(t, err)

	_, err = locked.ExecContext(t.Context(), "SELECT segment_id FROM segment_summaries WHERE segment_id=$1 FOR UPDATE", definition)
	require.NoError(t, err)

	for _, query := range []string{
		"SELECT effort_id FROM segment_standings WHERE effort_id=$1 FOR UPDATE",
		"SELECT effort_id FROM segment_awards WHERE effort_id=$1 FOR UPDATE",
	} {
		_, err = locked.ExecContext(t.Context(), query, effort)
		require.NoError(t, err)
	}
}
