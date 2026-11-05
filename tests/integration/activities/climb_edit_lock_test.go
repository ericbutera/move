//go:build integration

package activities_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestSportEditCanFinishBeforeClimbPublicationChecksTheSelection(t *testing.T) {
	t.Parallel()

	connection := teststorage.Connection(t)
	fixture := newClimbFixtureWithClient(t, connection.Client, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var editErr error

	measured, called := teststorage.DuringQuery(connection, "LIMIT 2 FOR SHARE", func() {
		_, editErr = fixture.repository.Update(ctx, fixture.reference.UserID, models.UpdateActivityRequest{
			ID: fixture.reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportVirtualRide))},
		})
	})
	require.NoError(t, activities.NewRepository(measured).CreateClimbs(t.Context(), fixture.reference))
	require.True(t, *called)
	require.NoError(t, editErr)

	require.Empty(t, fixture.analysis(t, 1).Climbs, "stale calculations cannot replace the edited selection")
}
