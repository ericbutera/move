package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestSavedSummaryUsesPublishedEdgesInsteadOfReclassifyingObservations(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{
		gpsSample(0, 0, 0, 100), gpsSample(0.0001, 10, 10, 110), gpsSample(0.0002, 20, 20, 200),
	}

	require.NoError(t, recording.SummarizeSaved(&value, []bool{false, true, false}))
	require.Equal(t, new(10.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(10.0), value.Summary.Metrics.Ascent)
	require.Equal(t, "continuous-samples-v1", value.Summary.Metrics.Provenance["distance"])
	require.Equal(t, new(20.0), value.Samples[2].Distance)

	value.Summary.Metrics = activity.Metrics{
		Distance: new(999.0), Ascent: new(888.0),
		Provenance: map[string]string{"distance": "recorded-session", "ascent": "recorded-session"},
	}
	require.NoError(t, recording.SummarizeSaved(&value, []bool{false, false, false}))
	require.Equal(t, new(999.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(888.0), value.Summary.Metrics.Ascent)
	require.Equal(t, "recorded-session", value.Summary.Metrics.Provenance["distance"])
}

func TestSavedSummaryRequiresOneDecisionPerObservationBeforeChangingMetrics(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{{Distance: new(0.0)}, {Distance: new(10.0)}}

	before := value

	require.ErrorIs(t, recording.SummarizeSaved(&value, []bool{false}), activity.ErrIncompleteRecording)
	require.Equal(t, before, value)
}

func TestSavedSummaryPreservesUntimedSensorOnlyAndEmptyOutcomes(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{{Distance: new(0.0)}, {Distance: new(0.0)}}

	require.NoError(t, recording.SummarizeSaved(&value, []bool{false, true}))
	require.Equal(t, new(0.0), value.Summary.Metrics.Distance)
	require.Nil(t, value.Summary.Metrics.Elapsed)
	require.Nil(t, value.Summary.Metrics.Ascent)
	require.Nil(t, value.Summary.Metrics.AverageHeartRate)

	value = recording.New(source())

	require.NoError(t, recording.SummarizeSaved(&value, nil))
	require.Nil(t, value.Summary.Metrics.Distance)
	require.Nil(t, value.Summary.Metrics.Elapsed)
}
