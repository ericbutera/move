package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingRecognizesBriefGPSDropoutWithoutBridgingSourceBreaks(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		sourceBreak, longGap, largeGap bool
		matched                        bool
	}{
		"missing fix with nearby resumption": {matched: true},
		"source break inside dropout":        {sourceBreak: true},
		"long dropout":                       {longGap: true},
		"large dropout":                      {largeGap: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			points := make([]segment.Point, 31)
			samples := make([]activity.Sample, len(points))
			start := time.Date(2026, time.November, 9, 12, 0, 0, 0, time.UTC)

			for index := range points {
				points[index] = segment.Point{Latitude: 40 + float64(index)*10/111195.0802335329}

				samples[index] = activity.Sample{Latitude: new(points[index].Latitude), Longitude: new(0.0), Time: new(start.Add(time.Duration(index) * time.Second))}
				if test.longGap && index >= 15 {
					samples[index].Time = new(samples[index].Time.Add(time.Minute))
				}
			}

			samples[14].Latitude, samples[14].Longitude = nil, nil

			samples[14].Break = test.sourceBreak
			if test.largeGap {
				samples[15].Latitude = new(points[15].Latitude + 0.001)
			}

			observations, err := segment.Observations(samples, recording.ProjectSamples(samples))
			require.NoError(t, err)

			definition := segment.Definition{Points: points, DistanceMeters: 300}

			efforts := segment.Match(definition, observations)
			if !test.matched {
				require.Empty(t, efforts)

				return
			}

			require.Len(t, efforts, 1)
			require.Equal(t, 0, efforts[0].FirstSample)
			require.Equal(t, 30, efforts[0].LastSample)
			require.InDelta(t, 30, *efforts[0].DurationSeconds, 1e-9)
			playback, err := segment.EffortPoints(samples, recording.ProjectSamples(samples), efforts[0])
			require.NoError(t, err)

			for _, point := range playback {
				if *point.SampleNo == 15 {
					require.True(t, point.Break)
				}
			}
		})
	}
}
