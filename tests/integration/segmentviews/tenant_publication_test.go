//go:build integration

package segmentviews_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAnotherTenantsGlobalPublicationCannotFreezeIncompletePersonalAchievements(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	shared := fixture.segment(t, "d", first)
	other := teststorage.User(t, fixture.client)
	own := publishPriorShortEffort(t, fixture, other)
	rival := publish(t, fixture.client, other, 3, 30, "c")
	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), rival))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateOverallStandings(t.Context(), shared))
	before, err := activities.NewRepository(fixture.client).Detail(t.Context(), other, rival.ID)
	require.NoError(t, err)
	require.Equal(t, new(1), before.AchievementCount)
	for _, id := range []uuid.UUID{own, shared} {
		require.NoError(t, views.CreateStandings(t.Context(), other, id))
		require.NoError(t, views.CreateSplitBests(t.Context(), other, id))
		require.NoError(t, views.CreateAchievements(t.Context(), other, id))
		require.NoError(t, views.CreateOverallStandings(t.Context(), id))
	}
	repository := activities.NewRepository(fixture.client)
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{rival}))
	after, err := repository.Detail(t.Context(), other, rival.ID)
	require.NoError(t, err)
	// Two personal segment awards plus the shared segment's overall award.
	require.Equal(t, new(3), after.AchievementCount)
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{rival}))
	repeated, err := repository.Detail(t.Context(), other, rival.ID)
	require.NoError(t, err)
	require.Equal(t, after, repeated, "unchanged retries preserve the completed result")
}

func publishPriorShortEffort(t *testing.T, fixture segmentHistory, owner uuid.UUID) uuid.UUID {
	t.Helper()
	definition, err := segment.Decode(t.Context(), "short.gpx", []byte(`<gpx version="1.1" creator="fixture" xmlns="http://www.topografix.com/GPX/1/1"><trk><trkseg><trkpt lat="40" lon="0"/><trkpt lat="40" lon="0.0004"/></trkseg></trk></gpx>`))
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat("e", 64), "file:///short.gpx"
	own, err := segments.New(fixture.client).Create(t.Context(), owner, definition)
	require.NoError(t, err)
	value := fixtureRecording(owner, 2, 15, "b")
	value.Samples = value.Samples[:2]
	prior := publishValue(t, fixture.client, value)
	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), prior))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateStandings(t.Context(), owner, own.ID))
	require.NoError(t, views.CreateAchievements(t.Context(), owner, own.ID))
	require.NoError(t, views.CreateOverallStandings(t.Context(), own.ID))
	return own.ID
}
