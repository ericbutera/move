package ingestion_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/location"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
)

type objects struct {
	continuity []recording.SampleDecision
	metadata   activity.SourceMetadata
	raw        []byte
	recording  activity.Recording
	reference  activity.Reference
	readError  error
	reads      int
	writes     int
}

func (storage *objects) ReadRawActivity(context.Context, activity.Import) ([]byte, error) {
	storage.reads++

	return storage.raw, storage.readError
}

func (storage *objects) ReadMetadata(context.Context, activity.Import) (activity.SourceMetadata, error) {
	return storage.metadata, nil
}

func (storage *objects) Summary(context.Context,
	activity.Import,
	string) (activity.Recording,
	activity.Reference,
	error,
) {
	return storage.recording, storage.reference, nil
}

type summaries struct {
	selected       activity.Reference
	selectionError error
	saves          int
	resolves       int
	source         string
}

func (storage *summaries) Save(_ context.Context, _ activity.Recording, reference activity.Reference) error {
	storage.saves++
	if storage.selected.RecordingID == uuid.Nil {
		storage.selected = reference
	}

	return nil
}

func (storage *summaries) Resolve(_ context.Context, _ activity.Reference, _ string, source string) error {
	storage.resolves++

	storage.source = source

	return nil
}

func (storage *summaries) Get(context.Context, uuid.UUID, uuid.UUID) (activity.Saved, error) {
	return activity.Saved{}, nil
}

type geocoder struct {
	calls int
	err   error
}

func (resolver *geocoder) Reverse(context.Context, float64, float64) (string, error) {
	resolver.calls++

	return "Brevard, North Carolina, United States", resolver.err
}

func createOutputs(t *testing.T, steps *ingestion.Activities, source activity.Import) string {
	t.Helper()

	id, err := steps.CreateActivitySamples(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}

	for _, create := range []func(context.Context, activity.Import, string) error{
		steps.CreateActivityDetail, steps.CreateActivitySummary, steps.CreateActivityRoute,
	} {
		if err := create(t.Context(), source, id); err != nil {
			t.Fatal(err)
		}
	}

	return id
}

func TestOutputStagesSaveBeforeLocation(t *testing.T) {
	t.Parallel()

	storage := &objects{
		raw: []byte(`<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1">
<trk>
<trkseg>
<trkpt lat="35" lon="-82"/>
</trkseg>
</trk>
</gpx>`),
		reference: activity.Reference{RecordingID: uuid.New()},
	}

	rows, resolver := &summaries{}, &geocoder{}

	steps := ingestion.Activities{Objects: storage, Recordings: storage, Summaries: rows, Geocoder: resolver}

	source := activity.Import{RawActivity: "file:///ride.gpx", OriginalFilename: "Morning.gpx"}

	uri := createOutputs(t, &steps, source)

	reference, err := steps.SaveActivity(t.Context(), source, uri)
	if err != nil {
		t.Fatal(err)
	}

	if err := steps.ResolveLocation(t.Context(), source, reference); err != nil {
		t.Fatal(err)
	}

	if storage.reads != 1 || storage.writes != 1 || rows.saves != 1 || rows.resolves != 1 || resolver.calls != 1 {
		t.Fatal("expected one parse/publication/save/enrichment")
	}

	if rows.source != location.Provenance {
		t.Fatal("place dataset provenance lost")
	}

	if storage.recording.Summary.Title != "Morning" {
		t.Fatal("title fallback lost")
	}
}

func TestInvalidContentIsNonRetryable(t *testing.T) {
	t.Parallel()

	storage := &objects{raw: []byte(`<TrainingCenterDatabase/>`)}

	steps := ingestion.Activities{Objects: storage, Recordings: storage}

	_, err := steps.CreateActivitySamples(t.Context(), activity.Import{RawActivity: "file:///ride.gpx"})

	var applicationError *temporal.ApplicationError

	if !errors.As(err, &applicationError) || !applicationError.NonRetryable() || storage.writes != 0 {
		t.Fatalf("invalid content published or retryable: %v", err)
	}
}

func TestLocationSkipsIndoorVirtualAndGPSFree(t *testing.T) {
	t.Parallel()

	yes, coordinate := true, 35.0

	for name, summary := range map[string]activity.Summary{
		"indoor":   {Context: activity.Context{Indoor: &yes}},
		"virtual":  {Context: activity.Context{Virtual: &yes}},
		"GPS-free": {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			storage := &objects{recording: activity.Recording{Summary: summary}}

			if name != "GPS-free" {
				storage.recording.Samples = []activity.Sample{{Latitude: &coordinate, Longitude: &coordinate}}
			}

			resolver, rows := &geocoder{}, &summaries{}

			steps := ingestion.Activities{Objects: storage, Recordings: storage, Summaries: rows, Geocoder: resolver}

			if err := steps.ResolveLocation(t.Context(), activity.Import{}, activity.Reference{}); err != nil {
				t.Fatal(err)
			}

			if resolver.calls != 0 || rows.resolves != 0 {
				t.Fatal("ineligible recording was geocoded")
			}
		})
	}
}

func (storage *objects) FirstCoordinate(_ context.Context, _ activity.Import, _ activity.Reference,
) (recordings.Coordinate, bool, error) {
	for _, sample := range storage.recording.Samples {
		if sample.Latitude != nil && sample.Longitude != nil {
			return recordings.Coordinate{Latitude: *sample.Latitude, Longitude: *sample.Longitude}, true, nil
		}
	}

	return recordings.Coordinate{}, false, nil
}

func TestDetailAppliesLinkedMetadataBeforeSelection(t *testing.T) {
	t.Parallel()

	storage := &objects{
		raw: []byte(`<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1">
<trk><trkseg><trkpt lat="35" lon="-82"/></trkseg></trk></gpx>`),
		metadata: activity.SourceMetadata{
			Provider: activity.ProviderStrava, Title: "Provider title", SportType: "Mountain Bike Ride",
		},
	}

	steps := ingestion.Activities{Objects: storage, Recordings: storage}

	createOutputs(t, &steps, activity.Import{
		RawActivity: "file:///ride.gpx", Metadata: &activity.ObjectReference{URI: "metadata"},
	})

	summary := storage.recording.Summary

	if summary.Title != "Provider title" || summary.Sport != activity.SportMountainBike {
		t.Fatal("linked provider fields were not applied before publication")
	}

	if storage.reads != 1 || storage.writes != 1 {
		t.Fatal("expected one decode/publication")
	}
}

func (storage *objects) CreateSamples(_ context.Context, value activity.Recording) (string, error) {
	storage.writes++

	storage.recording = value
	storage.continuity = recording.ProjectSamples(value.Samples)

	return storage.reference.RecordingID.String(), nil
}

func (storage *objects) Draft(context.Context, activity.Import, string) (activity.Recording, error) {
	return storage.recording, nil
}

func (storage *objects) SaveDetail(_ context.Context, _ activity.Import, _ string,
	metadata activity.SourceMetadata,
) error {
	if metadata.Provider != "" {
		recording.Enrich(&storage.recording, metadata)
	}

	return nil
}

func (storage *objects) SaveSummary(context.Context, activity.Import, string) error {
	return recording.SummarizeProjected(&storage.recording, storage.continuity)
}
func (storage *objects) SaveViews(context.Context, activity.Import, string) error { return nil }

func (storage *objects) SaveRoute(context.Context, activity.Import, string) error { return nil }

func TestOutputsShareOneDecodeAndDeriveSummaryAfterDetail(t *testing.T) {
	t.Parallel()

	storage := &objects{raw: []byte(
		`<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1"><trk><trkseg>
<trkpt lat="35" lon="-82"><time>2026-11-01T08:00:00Z</time></trkpt>
<trkpt lat="35.001" lon="-82.001"><time>2026-11-01T08:00:10Z</time></trkpt>
</trkseg></trk></gpx>`), metadata: activity.SourceMetadata{
		Provider: activity.ProviderStrava, Title: "Provider title", SportType: "Virtual Ride",
	}, reference: activity.Reference{RecordingID: uuid.New()}}

	steps := ingestion.Activities{Objects: storage, Recordings: storage}

	source := activity.Import{RawActivity: "file:///ride.gpx", Metadata: &activity.ObjectReference{URI: "metadata"}}

	id, err := steps.CreateActivitySamples(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}

	if storage.recording.Summary.Metrics.Distance != nil {
		t.Fatal("sample stage derived an aggregate")
	}

	if err := steps.CreateActivityDetail(t.Context(), source, id); err != nil {
		t.Fatal(err)
	}

	if storage.recording.Summary.Title != "Provider title" {
		t.Fatal("detail stage lost provider metadata")
	}

	if err := steps.CreateActivitySummary(t.Context(), source, id); err != nil {
		t.Fatal(err)
	}

	if storage.recording.Summary.Metrics.Distance == nil {
		t.Fatal("summary stage did not derive distance")
	}

	if err := steps.CreateActivityRoute(t.Context(), source, id); err != nil {
		t.Fatal(err)
	}

	if storage.reads != 1 || storage.writes != 1 {
		t.Fatal("output stages decoded or copied the source again")
	}
}

func TestContentFailurePayloadIsBounded(t *testing.T) {
	t.Parallel()

	storage := &objects{readError: fmt.Errorf("%w: %s", activity.ErrInvalidRecording, strings.Repeat("bad", 10000))}

	steps := ingestion.Activities{Objects: storage, Recordings: storage}

	_, err := steps.CreateActivitySamples(t.Context(), activity.Import{RawActivity: "file:///ride.gpx"})

	var failure *temporal.ApplicationError

	if !errors.As(err, &failure) || len(failure.Message()) > 1024 || errors.Unwrap(failure) != nil {
		t.Fatal("malformed-content diagnostics escaped the compact activity failure")
	}
}

func TestUnknownStravaJSONFailsWithoutPublishing(t *testing.T) {
	t.Parallel()

	storage := &objects{raw: []byte(`{"id":123}`)}
	steps := ingestion.Activities{Objects: storage, Recordings: storage}
	source := activity.Import{RawActivity: "file:///strava.json"}

	_, err := steps.CreateActivitySamples(t.Context(), source)

	var failure *temporal.ApplicationError

	if !errors.As(err, &failure) || !failure.NonRetryable() || storage.reads != 1 || storage.writes != 0 {
		t.Fatal("Strava JSON bypassed the shared decoder or claimed a saved recording")
	}
}

func (storage *summaries) SelectedReference(context.Context, uuid.UUID, uuid.UUID) (activity.Reference, error) {
	return storage.selected, storage.selectionError
}
