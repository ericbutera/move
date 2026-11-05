//go:build integration

package segments_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type routeEditFixture struct {
	repository *segments.Repository
	owner      uuid.UUID
	original   segment.Definition
	saved      segment.SavedSegment
}

func routeEditSetup(t *testing.T) routeEditFixture {
	t.Helper()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	repository := segments.New(client)
	source, err := repository.Builder(t.Context(), reference.UserID, models.SegmentBuilderRequest{ID: reference.ID, Page: 1})
	require.NoError(t, err)
	origin := cropFrom(source).Source()
	definition := segmentDefinition(t)
	definition.Builder = &origin
	saved, err := repository.Create(t.Context(), reference.UserID, definition)
	require.NoError(t, err)
	return routeEditFixture{repository, reference.UserID, definition, saved}
}

func TestRouteReplacementPreservesIdentityAndDeduplicatesSelectedSource(t *testing.T) {
	t.Parallel()
	fixture := routeEditSetup(t)
	reference := fixture.saved.Reference(fixture.owner)
	replacement := fixture.original
	replacement.SHA256 = strings.Repeat("b", 64)
	replacement.Title = "Changed crop"
	require.NoError(t, fixture.repository.Replace(t.Context(), reference, replacement))
	require.NoError(t, fixture.repository.Replace(t.Context(), reference, replacement))
	current, err := fixture.repository.Create(t.Context(), fixture.owner, replacement)
	require.NoError(t, err)
	require.Equal(t, fixture.saved.ID, current.ID)
	require.Equal(t, replacement.SHA256, current.SourceSHA256)
	require.Equal(t, replacement.Title, current.Title)
	reimported, err := fixture.repository.Create(t.Context(), fixture.owner, fixture.original)
	require.NoError(t, err)
	require.NotEqual(t, current.ID, reimported.ID)
}

func TestRouteReplacementFencesOldStatusDeletionAndEditor(t *testing.T) {
	t.Parallel()
	fixture := routeEditSetup(t)
	reference := fixture.saved.Reference(fixture.owner)
	replacement := fixture.original
	replacement.SHA256 = strings.Repeat("b", 64)
	require.NoError(t, fixture.repository.Replace(t.Context(), reference, replacement))
	changed, err := fixture.repository.SetProcessing(t.Context(), reference, segment.ProcessingReady)
	require.NoError(t, err)
	require.False(t, changed)
	require.NoError(t, fixture.repository.Delete(t.Context(), reference))
	replacement.SHA256 = strings.Repeat("c", 64)
	require.ErrorIs(t, fixture.repository.Replace(t.Context(), reference, replacement), segment.ErrBuilderChanged)
	builder, err := fixture.repository.EditBuilder(t.Context(), fixture.owner, models.SegmentRequest{ID: reference.ID})
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("b", 64), builder.Edit.SHA256)
	require.Equal(t, fixture.original.Builder.FirstSample, builder.Edit.FirstSample)
}

func TestRouteReplacementClearsUnavailableRouteMeasurements(t *testing.T) {
	t.Parallel()
	fixture := routeEditSetup(t)
	require.NotNil(t, fixture.saved.ElevationChangeM)
	replacement := fixture.original
	replacement.SHA256 = strings.Repeat("c", 64)
	replacement.ElevationChangeM, replacement.AverageGradePercent = nil, nil
	require.NoError(t, fixture.repository.Replace(t.Context(), fixture.saved.Reference(fixture.owner), replacement))
	saved, err := fixture.repository.Get(t.Context(), fixture.owner, fixture.saved.ID)
	require.NoError(t, err)
	require.Nil(t, saved.ElevationChangeM)
	require.Nil(t, saved.AverageGradePercent)
}
