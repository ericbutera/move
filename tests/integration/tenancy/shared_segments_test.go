//go:build integration

package tenancy_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSharedCatalogAndGlobalRanksDoNotGrantPrivateEffortOrMutationAccess(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository, views := segments.New(fixture.client), segmentviews.New(fixture.client)
	definition, err := segment.Decode(t.Context(), "shared.gpx", []byte(`<gpx version="1.1" creator="fixture" xmlns="http://www.topografix.com/GPX/1/1"><trk><trkseg><trkpt lat="40" lon="0"/><trkpt lat="40" lon="0.0004"/><trkpt lat="40" lon="0.0008"/><trkpt lat="40" lon="0.0012"/></trkseg></trk></gpx>`))
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = fixture.left.source.SHA256, "file:///shared.gpx"
	left, err := repository.Create(t.Context(), fixture.left.reference.UserID, definition)
	require.NoError(t, err)
	right, err := repository.Create(t.Context(), fixture.right.reference.UserID, definition)
	require.NoError(t, err)
	require.NotEqual(t, left.ID, right.ID)
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		require.NoError(t, repository.MatchActivity(t.Context(), tenant.reference))
		require.NoError(t, views.CreateActivityEffortViews(t.Context(), tenant.reference))
	}
	require.NoError(t, views.CreateStandings(t.Context(), fixture.left.reference.UserID, left.ID))
	shared, err := repository.Get(t.Context(), fixture.right.reference.UserID, left.ID)
	require.NoError(t, err)
	require.False(t, *shared.CanManage)
	route, err := views.Route(t.Context(), fixture.right.reference.UserID, left.ID)
	require.NoError(t, err)
	require.Len(t, route, 4)
	_, err = repository.Update(t.Context(), fixture.right.reference.UserID, models.UpdateSegmentRequest{ID: left.ID, Body: models.SegmentPatch{Title: new("foreign")}})
	require.ErrorIs(t, err, segment.ErrNotFound)
	ids, err := repository.DefinitionIDs(t.Context(), fixture.right.reference.UserID, uuid.Nil)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{right.ID}, ids)
	global, err := repository.GlobalDefinitionIDs(t.Context(), uuid.Nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{left.ID, right.ID}, global)
	require.NoError(t, views.CreateOverallStandings(t.Context(), left.ID))
	assertSharedLeaderboardPrivacy(t, fixture, left.ID)
}

func assertSharedLeaderboardPrivacy(t *testing.T, fixture tenantPair, id uuid.UUID) {
	t.Helper()
	views := segmentviews.New(fixture.client)
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		page, err := views.Efforts(t.Context(), tenant.reference.UserID, models.SegmentEffortsRequest{ID: id, Page: 1, Sort: models.SegmentSortOverall})
		require.NoError(t, err)
		require.Len(t, page.Efforts, 2)
		owners := 0
		for _, effort := range page.Efforts {
			require.Empty(t, effort.Points)
			if effort.IsOwner {
				owners++
				require.Equal(t, tenant.reference.ID, effort.ActivityID)
			} else {
				require.Equal(t, uuid.Nil, effort.ActivityID)
			}
		}
		require.Equal(t, 1, owners)
	}
	own, err := views.Efforts(t.Context(), fixture.left.reference.UserID, models.SegmentEffortsRequest{ID: id, Page: 1, Sort: models.SegmentSortRecent})
	require.NoError(t, err)
	require.Len(t, own.Efforts, 1)
	_, err = views.Comparison(t.Context(), fixture.right.reference.UserID, models.SegmentComparisonRequest{ID: id, Efforts: own.Efforts[0].ID.String()})
	require.ErrorIs(t, err, segment.ErrNotFound)
	personal, err := views.Efforts(t.Context(), fixture.right.reference.UserID, models.SegmentEffortsRequest{ID: id, Page: 1, Sort: models.SegmentSortRecent})
	require.NoError(t, err)
	require.Len(t, personal.Efforts, 1)
	require.Equal(t, fixture.right.reference.ID, personal.Efforts[0].ActivityID)
	require.NotEqual(t, own.Efforts[0].ID, personal.Efforts[0].ID)
}
