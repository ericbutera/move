//go:build integration

package activities_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func (fixture analysisFixture) mapData(t *testing.T) models.ActivityMap {
	t.Helper()
	result, err := fixture.repository.Map(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	return result
}

func TestActivityMapReadsCompletedLayersWithoutSourceQueries(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 2)
	before := fixture.mapData(t)
	require.Equal(t, "pending", before.Climbs.Status)
	require.Equal(t, "pending", before.Segments.Status)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	require.NoError(t, fixture.repository.CreateMatchingSummaries(t.Context(), []activity.Reference{fixture.reference}))
	saved := fixture.mapData(t)
	require.Equal(t, "empty", saved.Segments.Status)
	require.Equal(t, "ready", saved.Climbs.Status)
	require.Len(t, saved.Climbs.Overlays, 2)
	for _, climb := range saved.Climbs.Overlays {
		require.NotEmpty(t, climb.Parts)
	}
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE activity_samples,route_parts,segment_effort_points IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	current, err := fixture.repository.Map(ctx, fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	require.Equal(t, saved, current)
}

func TestActivityMapRejectsForeignAndReplacedSelections(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	_, err := fixture.repository.Map(t.Context(), uuid.New(), fixture.reference.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	replacement := fixture.replace(t)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	current := fixture.mapData(t)
	require.Equal(t, replacement.RecordingID, current.RecordingID)
	require.Equal(t, "pending", current.Climbs.Status)
	require.Empty(t, current.Climbs.Overlays)
	require.NoError(t, fixture.repository.Delete(t.Context(), fixture.reference.UserID, fixture.reference.ID))
	_, err = fixture.repository.Map(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
