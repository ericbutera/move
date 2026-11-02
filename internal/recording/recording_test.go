package recording_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/google/uuid"
)

func source() activity.Import {
	return activity.Import{
		UserID:      uuid.MustParse("c26756d4-47ce-440e-bc74-9811f3059ff8"),
		RawActivity: "file:///uploads/source", SHA256: strings.Repeat("a", 64), OriginalFilename: "Morning ride.tcx",
	}
}

func fixture(t *testing.T, name string) *bytes.Reader {
	t.Helper()

	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}

	return bytes.NewReader(data)
}

func TestGPXSummaryAndBreaks(t *testing.T) {
	t.Parallel()

	result, err := gpx.Decode(fixture(t, "ride.gpx"), source())
	if err != nil {
		t.Fatal(err)
	}

	if result.Summary.Title != "Hill repeats" || len(result.Samples) != 3 || !result.Samples[2].Break {
		t.Fatalf("lost title/samples/breaks: %+v", result)
	}

	assertTime(t, result.Summary.StartedAt, "2026-11-01T13:00:00Z")

	if result.Summary.UTCOffsetSeconds == nil || *result.Summary.UTCOffsetSeconds != -18000 {
		t.Fatal("source offset lost")
	}

	if result.Samples[0].Power == nil || *result.Samples[0].Power != 220 || result.Samples[1].HeartRate != nil {
		t.Fatal("sensor values or missingness lost")
	}

	metrics := result.Summary.Metrics
	if metrics.Distance == nil || *metrics.Distance > 200 || metrics.Ascent == nil || *metrics.Ascent != 10 {
		t.Fatalf("derived across a break or lost elevation: %+v", metrics)
	}

	if result.Summary.Context.Outdoor != nil {
		t.Fatal("GPS was treated as proof of outdoor activity")
	}
}

func TestTCXRecordedTimeAndFilename(t *testing.T) {
	t.Parallel()

	result, err := tcx.Decode(fixture(t, "ride.tcx"), source())
	if err != nil {
		t.Fatal(err)
	}

	if result.Summary.Title != "Morning ride" || len(result.Laps) != 1 || len(result.Samples) != 2 {
		t.Fatalf("lost summary/laps: %+v", result)
	}

	assertTime(t, result.Summary.StartedAt, "2026-11-01T13:00:00Z")

	metrics := result.Summary.Metrics
	if metrics.Distance == nil || *metrics.Distance != 250 || metrics.Elapsed == nil || *metrics.Elapsed != 60 ||
		metrics.Timer == nil || *metrics.Timer != 50 || metrics.Moving != nil {
		t.Fatalf("totals conflated: %+v", metrics)
	}

	if result.Samples[0].Latitude != nil || result.Samples[0].HeartRate == nil || result.Samples[0].Power == nil {
		t.Fatal("GPS-free sensor recording was lost")
	}
}

func TestUntimedRoute(t *testing.T) {
	t.Parallel()

	data := `<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1">
<metadata>
<time>2026-11-01T17:00:00Z</time>
</metadata>
<rte>
<rtept lat="0" lon="0">
<time>2026-11-01T08:00:00Z</time>
</rtept>
<rtept lat="0.01" lon="0.01"/>
</rte>
</gpx>`

	result, err := gpx.Decode(strings.NewReader(data), source())
	if err != nil {
		t.Fatal(err)
	}

	if result.Summary.StartedAt != nil || result.Summary.EndedAt != nil || result.Summary.Metrics.Elapsed != nil {
		t.Fatal("route acquired manufactured timing")
	}

	if result.Summary.LocationName != nil || result.Summary.Metrics.Distance == nil {
		t.Fatal("place guessed or geometry lost")
	}
}

func TestInvalidXML(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2"/>`,
		`<gpx version="1.1"/>`,
		`<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1"><trk/><trk/></gpx>`,
		`<!DOCTYPE gpx><gpx/>`,
		`<gpx`,
	} {
		t.Run(data, func(t *testing.T) {
			t.Parallel()

			_, err := gpx.Decode(strings.NewReader(data), source())
			if !errors.Is(err, activity.ErrInvalidRecording) {
				t.Fatalf("expected invalid recording: %v", err)
			}
		})
	}
}

func assertTime(t *testing.T, value *time.Time, expected string) {
	t.Helper()

	if value == nil || value.Format(time.RFC3339) != expected {
		t.Fatalf("time = %v; expected %s", value, expected)
	}
}
