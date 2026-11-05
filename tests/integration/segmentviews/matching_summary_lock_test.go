//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestMatchingPublicationFencesDefinitionChanges(t *testing.T) {
	t.Parallel()
	connection, fixture := newCountFixture(t)
	measured, called := teststorage.DuringQuery(connection, "FROM unnest($2::uuid[]) requested(id)", func() {
		contender, err := fixture.client.Tx(t.Context())
		require.NoError(t, err)
		defer func() { require.NoError(t, contender.Rollback()) }()
		_, err = contender.ExecContext(t.Context(),
			"SELECT pid FROM users WHERE pid=$1 FOR NO KEY UPDATE NOWAIT", fixture.reference.UserID)
		var failure *pgconn.PgError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, "55P03", failure.Code)
	})
	publishMatchingSummary(t, measured, fixture.reference)
	require.True(t, *called)
	createDefinitionWithHash(t, fixture.client, fixture.reference.UserID, "e")
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 0)
}

func TestMatchingPublicationDoesNotLockOtherRecordingOutputs(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	other := publish(t, fixture.client, fixture.reference.UserID, 2, 30, "b")
	publishMatchingSummary(t, fixture.client, other)
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "SELECT pid FROM users WHERE pid=$1 FOR SHARE", other.UserID)
	require.NoError(t, err)
	_, err = locked.ExecContext(t.Context(),
		"SELECT recording_id FROM recording_match_summaries WHERE recording_id=$1 FOR UPDATE", other.RecordingID)
	require.NoError(t, err)
	_, err = locked.ExecContext(t.Context(), "SELECT id FROM recordings WHERE id=$1 FOR UPDATE", other.RecordingID)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	require.NoError(t, activities.NewRepository(fixture.client).CreateMatchingSummaries(ctx,
		[]activity.Reference{fixture.reference}))
	requireSavedMatchingCount(t, fixture.client, other, 1)
}
