package recording_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func garminLinkedRecording() (activity.Recording, activity.SourceMetadata) {
	started := time.Date(2026, time.November, 1, 8, 0, 0, 0, time.UTC)
	value := recording.New(source())
	value.Kind = activity.KindActivity
	value.SetType(activity.TypeFields{Vocabulary: activity.FormatFIT, Sport: "cycling"})
	value.Summary.StartedAt = &started
	value.Summary.Metrics = activity.Metrics{Distance: new(1000.0), Elapsed: new(100.0)}

	return value, activity.SourceMetadata{
		Provider: activity.ProviderGarmin, Title: "Named ride", StartedAt: &started,
		DistanceMeters: new(1000.0001), ElapsedSeconds: new(100.0001), MovingSeconds: new(90.0),
	}
}

func TestGarminMovingRequiresMatchingNativeBoundsAndTotals(t *testing.T) {
	t.Parallel()

	value, metadata := garminLinkedRecording()
	recording.Enrich(&value, metadata)
	require.Equal(t, new(90.0), value.Summary.Metrics.Moving)
	require.Equal(t, "garmin/archive", value.Summary.Metrics.Provenance["moving"])
}

func TestGarminTrimmedSummaryNamesOriginalWithoutChangingItsTiming(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"distance", "elapsed", "start", "moving", "missing"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()

			value, metadata := garminLinkedRecording()
			conflictingGarminSummary(&metadata, field)
			recording.Enrich(&value, metadata)
			require.Equal(t, "Named ride", value.Summary.Title)
			require.Nil(t, value.Summary.Metrics.Moving)
			require.Equal(t, new(1000.0), value.Summary.Metrics.Distance)
			require.Equal(t, new(100.0), value.Summary.Metrics.Elapsed)
		})
	}
}

func conflictingGarminSummary(metadata *activity.SourceMetadata, field string) {
	switch field {
	case "distance":
		metadata.DistanceMeters = new(500.0)
	case "elapsed":
		metadata.ElapsedSeconds = new(50.0)
	case "start":
		metadata.StartedAt = new(metadata.StartedAt.Add(time.Second))
	case "moving":
		metadata.MovingSeconds = new(101.0)
	case "missing":
		metadata.ElapsedSeconds = nil
	}
}
