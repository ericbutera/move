package recording_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/stretchr/testify/require"
)

func TestXMLFallbackBoundsUseExtremaWithoutSortingSamples(t *testing.T) {
	t.Parallel()

	for _, format := range []string{"gpx", "tcx"} {
		for _, test := range []struct {
			name             string
			offsets          []int
			earliest, latest int
		}{
			{"ordered", []int{0, 60}, 0, 60},
			{"reversed", []int{60, 0}, 0, 60},
			{"interior-extrema", []int{30, 0, 60, 10}, 0, 60},
			{"duplicates", []int{0, 0}, 0, 0},
			{"sparse", []int{-1, 60, -1, 0, -1}, 0, 60},
			{"single", []int{-1, 15, -1}, 15, 15},
			{"untimed", []int{-1, -1}, -1, -1},
		} {
			t.Run(format+"/"+test.name, func(t *testing.T) {
				t.Parallel()

				result := decodeXMLTimes(t, format, test.offsets)
				require.Equal(t, observationTime(test.earliest), result.Summary.StartedAt)
				require.Equal(t, observationTime(test.latest), result.Summary.EndedAt)

				if test.earliest < 0 {
					require.Nil(t, result.Summary.Metrics.Elapsed)
				} else {
					require.Equal(t, new(float64(test.latest-test.earliest)), result.Summary.Metrics.Elapsed)
				}

				for index, offset := range test.offsets {
					require.Equal(t, observationTime(offset), result.Samples[index].Time)
				}
			})
		}
	}
}

func TestSampleBoundsDoNotReplaceNativeTimingOrCreateRouteDuration(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Summary.StartedAt, value.Summary.EndedAt = observationTime(10), observationTime(90)
	value.Summary.Metrics = activity.Metrics{Elapsed: new(70.0), Timer: new(50.0), Moving: new(40.0)}
	value.Samples = []activity.Sample{{Time: observationTime(100)}, {Time: observationTime(0)}}
	require.NoError(t, recording.Finish(&value))
	require.Equal(t, observationTime(10), value.Summary.StartedAt)
	require.Equal(t, observationTime(90), value.Summary.EndedAt)
	require.Equal(t, []*float64{new(70.0), new(50.0), new(40.0)},
		[]*float64{value.Summary.Metrics.Elapsed, value.Summary.Metrics.Timer, value.Summary.Metrics.Moving})

	value.Kind, value.Summary = activity.KindRoute, activity.Summary{}
	require.NoError(t, recording.Finish(&value))
	require.Nil(t, value.Summary.Metrics.Elapsed)
}

func observationTime(offset int) *time.Time {
	if offset < 0 {
		return nil
	}

	return new(time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC).Add(time.Duration(offset) * time.Second))
}

func decodeXMLTimes(t *testing.T, format string, offsets []int) activity.Recording {
	t.Helper()

	var points strings.Builder

	for _, offset := range offsets {
		instant := ""
		if timestamp := observationTime(offset); timestamp != nil {
			instant = timestamp.Format(time.RFC3339)
		}

		if format == "gpx" {
			fmt.Fprintf(&points, "<trkpt><time>%s</time></trkpt>", instant)
		} else {
			fmt.Fprintf(&points, "<Trackpoint><Time>%s</Time></Trackpoint>", instant)
		}
	}

	if format == "tcx" {
		return decodeTCXLaps(t, "<Lap><Track>"+points.String()+"</Track></Lap>")
	}

	input := `<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1"><trk><trkseg>` +
		points.String() + "</trkseg></trk></gpx>"
	result, err := gpx.Decode(strings.NewReader(input), source())
	require.NoError(t, err)

	return result
}

func decodeTCXLaps(t *testing.T, laps string) activity.Recording {
	t.Helper()

	input := `<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">` +
		`<Activities><Activity Sport="Biking">` + laps + "</Activity></Activities></TrainingCenterDatabase>"
	result, err := tcx.Decode(strings.NewReader(input), source())
	require.NoError(t, err)

	return result
}
