package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestLinkedMetadataPreservesNativeTotals(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Kind = activity.KindActivity
	value.SetType(activity.TypeFields{Vocabulary: activity.FormatTCX, Sport: "Biking"})
	value.Summary.Metrics = activity.Metrics{Distance: new(1000.0), Elapsed: new(100.0), Ascent: new(20.0)}
	recording.Enrich(&value, activity.SourceMetadata{
		Provider: activity.ProviderStrava, Title: "My ride",
		SportType: "Virtual Ride", DistanceMeters: new(999.0), MovingSeconds: new(90.0), AscentMeters: new(99.0),
	})
	require.Equal(t, "My ride", value.Summary.Title)
	require.Equal(t, activity.SportVirtualRide, value.Summary.Sport)
	require.Equal(t, new(true), value.Summary.Context.Virtual)
	require.Equal(t, new(1000.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(100.0), value.Summary.Metrics.Elapsed)
	require.Equal(t, new(20.0), value.Summary.Metrics.Ascent)
	require.Equal(t, new(90.0), value.Summary.Metrics.Moving)
	require.Equal(t, "strava/archive", value.Summary.Metrics.Provenance["moving"])
	recording.Enrich(&value, activity.SourceMetadata{Provider: activity.ProviderStrava, MovingSeconds: new(80.0)})
	require.Equal(t, new(90.0), value.Summary.Metrics.Moving)
}

func TestMetadataCannotGiveRouteTiming(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Kind = activity.KindRoute
	recording.Enrich(&value, activity.SourceMetadata{Provider: activity.ProviderStrava, MovingSeconds: new(90.0)})
	require.Nil(t, value.Summary.Metrics.Moving)
	require.Nil(t, value.Summary.StartedAt)
}

func TestArchiveWithoutTrainerPreservesNativeDeclaration(t *testing.T) {
	t.Parallel()

	value := activity.Recording{}
	value.SetType(activity.TypeFields{Vocabulary: activity.FormatFIT, Sport: "cycling", Trainer: new(true)})
	recording.Enrich(&value, activity.SourceMetadata{Provider: activity.ProviderStrava, SportType: "Ride"})
	require.Equal(t, new(true), value.TypeFields.Trainer)
	require.Equal(t, new(true), value.Summary.Context.Indoor)
}

func TestGenericArchiveMetadataCannotEraseNativeCreatorContext(t *testing.T) {
	t.Parallel()

	for _, item := range []struct {
		context activity.Context
		sport   activity.Sport
	}{
		{activity.Context{Virtual: new(true)}, activity.SportVirtualRide},
		{activity.Context{Indoor: new(true)}, activity.SportIndoorTrainerRide},
	} {
		value := recording.New(source())
		value.SetType(activity.TypeFields{Vocabulary: activity.FormatFIT, Sport: "cycling"})
		value.Summary.Context.Merge(item.context)
		recording.Enrich(&value, activity.SourceMetadata{Provider: activity.ProviderStrava, SportType: "Ride", Trainer: new(false)})
		require.Equal(t, item.context, value.Summary.Context)
		require.Equal(t, item.sport, value.Summary.Sport)
	}
}
