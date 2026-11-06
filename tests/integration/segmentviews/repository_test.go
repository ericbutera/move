//go:build integration

package segmentviews_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/mapimages"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSavedSegmentSurfacesKeepTiesAwardsSelectionsAndOwnerIsolation(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	definition := createDefinition(t, client, owner)
	views := segmentviews.New(client)
	first := publish(t, client, owner, 1, 30, "a")
	second := publish(t, client, owner, 2, 20, "b")
	third := publish(t, client, owner, 3, 20, "c")
	for _, reference := range []activity.Reference{first, second, third} {
		require.NoError(t, segments.New(client).MatchDefinition(t.Context(), reference, definition.ID))
		require.NoError(t, views.CreateEffortViews(t.Context(), reference, definition.ID))
	}
	require.NoError(t, views.CreateStandings(t.Context(), owner, definition.ID))
	require.NoError(t, views.CreateAchievements(t.Context(), owner, definition.ID))
	request := models.SegmentEffortsRequest{ID: definition.ID, Page: 1, Sort: "fastest"}
	page, err := views.Efforts(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, page.Efforts, 3)
	require.Equal(t, 1, *page.Efforts[0].Rank)
	require.Equal(t, 1, *page.Efforts[1].Rank)
	require.Equal(t, 3, *page.Efforts[2].Rank)
	selected := models.SegmentComparisonRequest{
		ID:      definition.ID,
		Efforts: page.Efforts[2].ID.String() + "," + page.Efforts[0].ID.String(),
	}
	comparison, err := views.Comparison(t.Context(), owner, selected)
	require.NoError(t, err)
	require.Equal(t, page.Efforts[2].ID, comparison.Efforts[0].ID)
	require.Len(t, comparison.Efforts[0].Points, 4)
	require.InDelta(t, 1, comparison.Efforts[0].Points[3].Progress, 1e-9)
	require.Equal(t, 30.0, comparison.Efforts[0].Points[3].ElapsedSeconds)
	require.Equal(t, segment.AwardFirst, *page.Efforts[2].Award)
	require.Equal(t, segment.AwardPersonalBest, *page.Efforts[0].Award)
	require.Equal(t, segment.AwardMatchedBest, *page.Efforts[1].Award)
	_, err = views.Comparison(t.Context(), other, selected)
	require.ErrorIs(t, err, segment.ErrNotFound)
	privatePage, readErr := views.Efforts(t.Context(), other, request)
	require.NoError(t, readErr)
	require.Empty(t, privatePage.Efforts)
	require.NoError(t, activities.NewRepository(client).Delete(t.Context(), owner, second.ID))
	require.NoError(t, views.CreateStandings(t.Context(), owner, definition.ID))
	require.NoError(t, views.CreateAchievements(t.Context(), owner, definition.ID))
	page, err = views.Efforts(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, page.Efforts, 2)
	require.Equal(t, third.ID, page.Efforts[0].ActivityID)
	require.Equal(t, segment.AwardMatchedBest, *page.Efforts[0].Award)
	require.NoError(t, views.CreateAchievements(t.Context(), owner, definition.ID), "retry is idempotent")
}

func TestMapsUseCurrentSavedSelectionsAndInvalidateOnSportEditAndDeletion(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	reference := publish(t, client, owner, 1, 30, "a")
	projections := heatmaps.New(client)
	require.NoError(t, projections.Prepare(t.Context(), reference))
	require.NoError(t, projections.Prepare(t.Context(), reference))
	metadata, err := projections.Metadata(t.Context(), owner, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, metadata.Count)
	private, err := projections.Metadata(t.Context(), other, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Zero(t, private.Count)
	data, err := projections.Tile(t.Context(), owner, models.HeatmapTileRequest{})
	require.NoError(t, err)
	_, err = png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	snapshots := mapimages.New(client, fakeRenderer{})
	require.NoError(t, snapshots.Prepare(t.Context(), reference))
	for _, theme := range []string{"light", "dark"} {
		data, err = snapshots.Image(t.Context(), owner, reference.ID, theme)
		require.NoError(t, err)
		require.NotEmpty(t, data)
	}
	_, err = snapshots.Image(t.Context(), other, reference.ID, "light")
	require.ErrorIs(t, err, activity.ErrNotFound)
	summaries := activities.NewRepository(client)
	_, err = summaries.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID: reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportVirtualRide))},
	})
	require.NoError(t, err)
	require.NoError(t, projections.Prepare(t.Context(), reference), "a late worker cannot restore virtual geography")
	metadata, err = projections.Metadata(t.Context(), owner, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Zero(t, metadata.Count)
	_, err = snapshots.Image(t.Context(), owner, reference.ID, "light")
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.NoError(t, summaries.Delete(t.Context(), owner, reference.ID))
	require.NoError(t, snapshots.Prepare(t.Context(), reference))
}

func createDefinition(t *testing.T, client *ent.Client, owner uuid.UUID) segment.SavedSegment {
	t.Helper()
	return createDefinitionWithHash(t, client, owner, "d")
}

func createDefinitionWithHash(t *testing.T, client *ent.Client, owner uuid.UUID, hash string) segment.SavedSegment {
	t.Helper()
	data := []byte(`<gpx version="1.1" creator="fixture" xmlns="http://www.topografix.com/GPX/1/1"><trk><trkseg>
 <trkpt lat="40" lon="0"/><trkpt lat="40" lon="0.0004"/>
 <trkpt lat="40" lon="0.0008"/><trkpt lat="40" lon="0.0012"/></trkseg></trk></gpx>`)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat(hash, 64)[:64], "file:///route.gpx"
	saved, err := segments.New(client).Create(t.Context(), owner, definition)
	require.NoError(t, err)
	return saved
}

func publish(t *testing.T, client *ent.Client, owner uuid.UUID, day int, duration float64, hash string) activity.Reference {
	t.Helper()
	return publishValue(t, client, fixtureRecording(owner, day, duration, hash))
}

func fixtureRecording(owner uuid.UUID, day int, duration float64, hash string) activity.Recording {
	source := activity.Import{UserID: owner, SHA256: strings.Repeat(hash, 64), RawActivity: "file:///fixture" + hash}
	value := recording.New(source)
	start := time.Date(2026, time.November, day, 12, 0, 0, 0, time.UTC)
	value.Summary = activity.Summary{
		Title: "Fixture ride", Sport: activity.SportMountainBike,
		StartedAt: &start, Context: activity.Context{Outdoor: new(true)},
	}
	for index := range 4 {
		instant := start.Add(time.Duration(float64(index) * duration / 3 * float64(time.Second)))
		value.Samples = append(value.Samples, activity.Sample{
			Time: &instant, Latitude: new(40.0),
			Longitude: new(float64(index) * 0.0004), Distance: new(float64(index) * 34.1),
		})
	}
	return value
}

func publishValue(t *testing.T, client *ent.Client, value activity.Recording) activity.Reference {
	t.Helper()
	recorded := recordings.New(client)
	saved, reference := teststorage.CompleteRecording(t, recorded, value)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))
	return reference
}

type fakeRenderer struct{}

func (fakeRenderer) Enabled() bool { return true }
func (fakeRenderer) Render(_ context.Context, _ []activity.RoutePart, _ string) ([]byte, error) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
