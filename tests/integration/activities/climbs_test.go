//go:build integration

package activities_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSavedClimbsHaveIndependentStatusStablePagesAndOverlays(t *testing.T) {
	t.Parallel()

	fixture := newClimbFixture(t, 26)
	require.Equal(t, "pending", fixture.analysis(t, 1).Status.Climbs)
	require.NoError(t, fixture.repository.RecordClimbFailure(t.Context(), fixture.reference, "Climb failure"))
	require.Equal(t, "failed", fixture.analysis(t, 1).Status.Climbs)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	first, last := fixture.analysis(t, 1), fixture.analysis(t, 2)
	require.Equal(t, "ready", first.Status.Climbs)
	require.Equal(t, "pending", first.Status.Signals)
	require.Equal(t, 26, first.ClimbCount)
	require.Len(t, first.Climbs, 25)
	require.Len(t, last.Climbs, 1)
	require.Equal(t, 26, last.Climbs[0].Sequence)
	require.Equal(t, new(30.0), first.Climbs[0].AscentM)
	require.Equal(t, new(10.0), first.Climbs[0].AverageGradePercent)
	require.Equal(t, [2]int{100, 103}, [2]int{last.Climbs[0].FirstSample, last.Climbs[0].LastSample})
	route := fixture.overlay(t, last.Climbs[0])
	require.Equal(t, "ready", route.Status)
	require.Len(t, route.Parts[0].Points, 4)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	require.Equal(t, last, fixture.analysis(t, 2))
	require.Equal(t, route, fixture.overlay(t, last.Climbs[0]))
}

func TestClimbPublicationAndReadsKeepOwnerSelectionAndDeletionGuards(t *testing.T) {
	t.Parallel()

	fixture := newClimbFixture(t, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	before := fixture.analysis(t, 1)
	request := models.ClimbRouteRequest{ID: fixture.reference.ID, ClimbID: uuid.MustParse(before.Climbs[0].ID)}
	_, err := fixture.repository.ClimbRoute(t.Context(), teststorage.User(t, fixture.client), request)
	require.ErrorIs(t, err, activity.ErrNotFound)
	stale := fixture.reference
	stale.SHA256 = strings.Repeat("f", 64)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), stale))
	require.Equal(t, before, fixture.analysis(t, 1))
	_, err = fixture.repository.Update(t.Context(), fixture.reference.UserID, models.UpdateActivityRequest{
		ID: fixture.reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportVirtualRide))},
	})
	require.NoError(t, err)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	require.Equal(t, "unavailable", fixture.analysis(t, 1).Status.Climbs)
	_, err = fixture.repository.ClimbRoute(t.Context(), fixture.reference.UserID, request)
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.NoError(t, fixture.repository.Delete(t.Context(), fixture.reference.UserID, fixture.reference.ID))
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
}

func TestReplacementCannotServeOrRestoreOldClimbOverlays(t *testing.T) {
	t.Parallel()

	fixture := newClimbFixture(t, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	old := fixture.analysis(t, 1).Climbs[0]
	replacement := fixture.replace(t)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	_, err := fixture.repository.ClimbRoute(t.Context(), fixture.reference.UserID,
		models.ClimbRouteRequest{ID: fixture.reference.ID, ClimbID: uuid.MustParse(old.ID)})
	require.ErrorIs(t, err, activity.ErrNotFound)
	fixture.reference = replacement
	require.Equal(t, "pending", fixture.analysis(t, 1).Status.Climbs)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	current := fixture.analysis(t, 1).Climbs[0]
	require.NotEqual(t, old.ID, current.ID)
	require.Equal(t, old.AscentM, current.AscentM)
	require.Equal(t, old.FirstSample, current.FirstSample)
}
