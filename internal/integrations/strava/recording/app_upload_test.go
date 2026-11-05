package recording_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	common "github.com/ericbutera/move/internal/recording"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/stretchr/testify/require"
)

func appUpload(t *testing.T) activity.Recording {
	t.Helper()

	value, err := stravarecording.Decode(bytes.NewReader(fixtures.StravaAppUpload()), activity.Import{})
	require.NoError(t, err)

	return value
}

func TestAppUploadRetainsNativeTotalsUntilSharedSummary(t *testing.T) {
	t.Parallel()
	value := appUpload(t)
	require.Equal(t, activity.SportHike, value.Summary.Sport)
	require.Equal(t, "Fixture hike", value.Summary.Title)
	require.Equal(t, new(-4*60*60), value.Summary.UTCOffsetSeconds)
	require.Equal(t, activity.Metrics{
		Distance: new(30.0), Elapsed: new(12.0), Timer: new(5.0),
		Provenance: map[string]string{
			"distance": "strava/app-upload", "elapsed": "strava/app-upload", "timer": "strava/app-upload",
		},
	}, value.Summary.Metrics)
	common.Summarize(&value)
	require.Equal(t, new(30.0), value.Summary.Metrics.Distance)
	require.Nil(t, value.Summary.Metrics.Moving)
}

func TestAppUploadIndexesFieldsAndPreservesFractionalTimesAndMissingValues(t *testing.T) {
	t.Parallel()
	value := appUpload(t)
	require.Len(t, value.Samples, 4)
	require.Equal(t, new(time.Unix(1600000000, 123).UTC()), value.Samples[0].Time)
	require.Equal(t, new(time.Unix(1600000010, 500000456).UTC()), value.Samples[2].Time)
	require.Equal(t, new(35.00004), value.Samples[1].Latitude)
	require.Nil(t, value.Samples[0].Speed)
	require.Equal(t, new(0.0), value.Samples[1].Speed)
	require.Nil(t, value.Samples[1].Elevation)
	require.Nil(t, value.Samples[2].Speed)
	require.Equal(t, value.Samples[3].Time, value.Summary.EndedAt)
}

func TestAppUploadPreservesPauseCodesAndFencesSampleContinuity(t *testing.T) {
	t.Parallel()
	value := appUpload(t)
	require.Equal(t, []activity.Event{
		{Time: new(time.Unix(1600000002, 0).UTC()), Kind: "strava/pause_type", Type: "0"},
		{Time: new(time.Unix(1600000009, 0).UTC()), Kind: "strava/pause_type", Type: "1"},
	}, value.Events)
	require.Equal(t, []bool{true, false, true, false}, []bool{
		value.Samples[0].Break, value.Samples[1].Break, value.Samples[2].Break, value.Samples[3].Break,
	})
}

func TestAppUploadRejectsUnsupportedOrMalformedShapes(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, before, after string }{
		{"axis", `"time_series_field":"time"`, `"time_series_field":"elapsed"`},
		{"duplicate field", `"h_accuracy"`, `"speed"`},
		{"unknown field", `"h_accuracy"`, `"speed_mph"`},
		{"declared units", `"fields":["distance"`, `"units":"imperial","fields":["distance"`},
		{"row width", `0,[35,-82],1600000000.000000123`, `0,1600000000.000000123`},
		{"missing time", `1600000000.000000123`, `null`},
		{"invalid number", `1600000001.5,0,null`, `1600000001.5,"fast",null`},
		{"invalid coordinate", `[35,-82]`, `[35]`},
		{"invalid total", `"timer_time":5`, `"timer_time":-1`},
		{"invalid event", `[0,1600000002]`, `[null,1600000002]`},
		{"timestamp range", `1600000000.000000123`, `1e99999999`},
		{"ambiguous bundle", `"metadata":`, `"activity":"e30=","metadata":`},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			raw := strings.Replace(string(fixtures.StravaAppUpload()), test.before, test.after, 1)
			_, err := stravarecording.Decode(strings.NewReader(raw), activity.Import{})
			require.ErrorIs(t, err, activity.ErrInvalidRecording)
		})
	}
}
