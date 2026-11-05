//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestVerifiedMetadataConvergesInEitherArchiveOrder(t *testing.T) {
	t.Parallel()
	for _, linkedFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "Garmin first", true: "Strava first"}[linkedFirst], func(t *testing.T) {
			t.Parallel()
			fixture := newMetadataFixture(t)
			linked := fixture.linked(t, "Virtual fixture", "Virtual Ride")
			sources := []activity.Import{fixture.native, linked}
			if linkedFirst {
				sources[0], sources[1] = sources[1], sources[0]
			}
			first := fixture.importSource(t, sources[0])
			selected := fixture.importSource(t, sources[1])
			require.Equal(t, first.ID, selected.ID)
			details, err := fixture.repository.Detail(t.Context(), selected.UserID, selected.ID)
			require.NoError(t, err)
			require.Equal(t, "Virtual fixture", details.Title)
			require.Equal(t, new(true), details.Context.Virtual)
			require.Equal(t, new(250.0), details.Metrics.Distance)
			require.Equal(t, new(70.0), details.Metrics.Elapsed)
			require.Equal(t, new(60.0), details.Metrics.Moving)
			require.Equal(t, selected, fixture.importSource(t, linked))
			require.Equal(t, selected, fixture.importSource(t, fixture.native))
		})
	}
}

func TestLateMetadataPreservesNativeObservationsAndUserEdits(t *testing.T) {
	t.Parallel()
	fixture := newMetadataFixture(t)
	first := fixture.importSource(t, fixture.native)
	before := fixture.read(t, first)
	_, err := fixture.repository.Update(t.Context(), first.UserID, models.UpdateActivityRequest{
		ID:   first.ID,
		Body: models.ActivityPatch{Title: new("My title"), Sport: new(models.SportFilter(activity.SportGravelRide)), LocationName: new("My place")},
	})
	require.NoError(t, err)
	require.NoError(t, fixture.repository.RecordHeartRateZoneFailure(t.Context(), first, "old failure"))
	selected := fixture.importSource(t, fixture.linked(t, "Provider title", "Virtual Ride"))
	after := fixture.read(t, selected)
	require.Equal(t, before.Samples, after.Samples)
	require.Equal(t, before.Laps, after.Laps)
	require.Equal(t, before.Events, after.Events)
	before.Summary.Metrics.Moving = new(60.0)
	before.Summary.Metrics.Provenance["moving"] = "strava/archive"
	require.Equal(t, before.Summary.Metrics, after.Summary.Metrics)
	requireMetadataEdits(t, fixture, selected)
}

func requireMetadataEdits(t *testing.T, fixture metadataFixture, selected activity.Reference) {
	t.Helper()
	details, err := fixture.repository.Detail(t.Context(), selected.UserID, selected.ID)
	require.NoError(t, err)
	require.Equal(t, "My title", details.Title)
	require.Equal(t, activity.SportGravelRide, details.Sport)
	require.Equal(t, new("My place"), details.LocationName)
	row, err := fixture.client.Activity.Get(t.Context(), selected.ID)
	require.NoError(t, err)
	require.Nil(t, row.HeartRateZonesError)
}

func TestConflictingMetadataDoesNotReplaceTheFirstVerifiedRelation(t *testing.T) {
	t.Parallel()
	fixture := newMetadataFixture(t)
	first := fixture.importSource(t, fixture.linked(t, "First title", "Virtual Ride"))
	conflicting := fixture.linked(t, "Conflicting title", "Ride")
	require.Equal(t, first, fixture.importSource(t, conflicting))
	value := fixture.read(t, first)
	require.Equal(t, "First title", value.Summary.Title)
	require.Equal(t, new(true), value.Summary.Context.Virtual)
	metadata, err := fixture.objects.ReadMetadata(t.Context(), conflicting)
	require.NoError(t, err)
	require.Equal(t, "Conflicting title", metadata.Title)
}

func TestLateMetadataPublicationCannotReviveDeletion(t *testing.T) {
	t.Parallel()
	fixture := newMetadataFixture(t)
	first := fixture.importSource(t, fixture.native)
	linked := fixture.linked(t, "Late metadata", "Virtual Ride")
	replacement, err := fixture.steps.PrepareMetadata(t.Context(), linked, first)
	require.NoError(t, err)
	require.NotEmpty(t, replacement)
	id, err := fixture.steps.CreateReplacementSamples(t.Context(), replacement)
	require.NoError(t, err)
	fixture.outputs(t, replacement.Source, id)
	require.NoError(t, fixture.repository.Delete(t.Context(), first.UserID, first.ID))
	_, err = fixture.steps.SaveReplacementActivity(t.Context(), replacement, id)
	require.Error(t, err)
	_, err = fixture.repository.Detail(t.Context(), first.UserID, first.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
