//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestHeatmapPublicationFencesConcurrentSourceChanges(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	reference := publish(t, connection.Client, teststorage.User(t, connection.Client), 1, 30, "a")
	measured, called := teststorage.DuringQuery(connection, "WITH geography AS", func() {
		contender, err := connection.Client.Tx(t.Context())
		require.NoError(t, err)
		defer func() { require.NoError(t, contender.Rollback()) }()
		_, err = contender.ExecContext(t.Context(), "SELECT id FROM activities WHERE id=$1 FOR UPDATE NOWAIT", reference.ID)
		var failure *pgconn.PgError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, "55P03", failure.Code)
	})
	require.NoError(t, heatmaps.New(measured).Prepare(t.Context(), reference))
	require.True(t, *called)
}

func TestHeatmapPublicationAndDeletionDoNotLockOtherContributions(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 30, "a"), fixture.record(t, 2, 30, "b")
	repository := heatmaps.New(fixture.client)
	require.NoError(t, repository.Prepare(t.Context(), second))
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "SELECT activity_id FROM heatmap_contributions WHERE activity_id=$1 FOR UPDATE", second.ID)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	require.NoError(t, repository.Prepare(ctx, first))
	require.NoError(t, activities.NewRepository(fixture.client).Delete(ctx, fixture.owner, first.ID))
	metadata, err := repository.Metadata(ctx, fixture.owner, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, metadata.Count)
}

func TestHeatmapPublicationVerifiesTheActualRecordingChecksum(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	_, err := fixture.client.ExecContext(t.Context(), "UPDATE recordings SET sha256=repeat('f',64) WHERE id=$1", reference.RecordingID)
	require.NoError(t, err)
	require.NoError(t, heatmaps.New(fixture.client).Prepare(t.Context(), reference))
	requireHeatmapCounts(t, fixture.client, reference, 0, 1)
}
