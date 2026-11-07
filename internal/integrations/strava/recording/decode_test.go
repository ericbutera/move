package recording_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	"github.com/stretchr/testify/require"
)

func sourceBundle(t *testing.T, streams, utcOffset string) []byte {
	t.Helper()

	input := stravarecording.Bundle{Activity: fmt.Appendf(nil, `
{
  "id": 12,
  "name": "Fixture ride",
  "sport_type": "Ride",
  "start_date": "2026-10-15T10:00:00Z",
  "utc_offset": %s,
  "distance": 500,
  "elapsed_time": 60,
  "moving_time": 50,
  "average_watts": 150
}
`, utcOffset)}
	if streams != "" {
		input.Streams = []byte(streams)
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)

	return data
}

func TestStravaSamplesEnterSharedRecording(t *testing.T) {
	t.Parallel()
	data := sourceBundle(t, `
{
  "time": {
    "data": [
      0,
      30,
      60
    ]
  },
  "latlng": {
    "data": [
      [
        35,
        -82
      ],
      [
        35.001,
        -82
      ],
      [
        35.002,
        -82
      ]
    ]
  },
  "watts": {
    "data": [
      0,
      150,
      200
    ]
  },
  "heartrate": {
    "data": [
      null,
      120,
      130
    ]
  }
}
`, "-18000.0")
	value, err := stravarecording.Decode(bytes.NewReader(data), activity.Import{})
	require.NoError(t, err)
	require.Equal(t, activity.SportRide, value.Summary.Sport)
	require.Len(t, value.Samples, 3)
	require.Zero(t, *value.Samples[0].Power)
	require.Nil(t, value.Samples[0].HeartRate)
	require.InDelta(t, 500, *value.Summary.Metrics.Distance, 0.001)
	require.InDelta(t, 50, *value.Summary.Metrics.Moving, 0.001)
	require.Nil(t, value.Summary.Metrics.Timer)
	require.Equal(t, value.Summary.StartedAt.Add(30_000_000_000), *value.Samples[1].Time)
}

func TestNoStreamsRetainsMetadataWithoutInventedSamples(t *testing.T) {
	t.Parallel()
	value, err := stravarecording.Decode(bytes.NewReader(sourceBundle(t, "", "-18000.0")), activity.Import{})
	require.NoError(t, err)
	require.Empty(t, value.Samples)
	require.Equal(t, "Fixture ride", value.Summary.Title)
	require.InDelta(t, 150, *value.Summary.Metrics.AveragePower, 0.001)
}

func TestMisalignedStreamsAreNotPublished(t *testing.T) {
	t.Parallel()
	_, err := stravarecording.Decode(bytes.NewReader(sourceBundle(t,
		`{"time":{"data":[0,1]},"watts":{"data":[150]}}`, "-18000.0")),
		activity.Import{})
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}

func TestStravaUTCOffsetRetainsWholeSeconds(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		name, input string
		expected    *int
	}{
		{name: "integer", input: "-18000", expected: new(-18000)},
		{name: "decimal", input: "-18000.0", expected: new(-18000)},
		{name: "positive", input: "19800.0", expected: new(19800)},
		{name: "zero", input: "0.0", expected: new(0)},
		{name: "missing", input: "null"},
	} {
		t.Run(example.name, func(t *testing.T) {
			t.Parallel()

			value, err := stravarecording.Decode(bytes.NewReader(sourceBundle(t, "", example.input)), activity.Import{})
			require.NoError(t, err)
			require.Equal(t, example.expected, value.Summary.UTCOffsetSeconds)
		})
	}
}

func TestStravaUTCOffsetRejectsInvalidSeconds(t *testing.T) {
	t.Parallel()

	for _, offset := range []string{"-18000.5", "86401", "-86401"} {
		t.Run(offset, func(t *testing.T) {
			t.Parallel()

			_, err := stravarecording.Decode(bytes.NewReader(sourceBundle(t, "", offset)), activity.Import{})
			require.ErrorIs(t, err, activity.ErrInvalidRecording)
		})
	}
}
