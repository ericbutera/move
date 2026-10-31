package bulk_test

import (
	"testing"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/test/fixtures"
	bulkhelpers "github.com/ericbutera/move/internal/test/helpers/bulk"
	worker "github.com/ericbutera/move/workers/bulk"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestArchiveContentsIdentifyOneProvider(t *testing.T) {
	for _, example := range []struct {
		name     string
		data     []byte
		expected bulk.Provider
	}{
		{"garmin", lo.Must(fixtures.GarminExport(1)), bulk.Garmin},
		{"strava", lo.Must(fixtures.IndexedStravaExport(1)), bulk.Strava},
		{"mixed", lo.Must(fixtures.StravaExport([]fixtures.ArchiveFile{{Name: "DI_CONNECT/DI-Connect-Fitness-Uploaded-Files/ride.fit", Data: []byte("synthetic")}})), ""},
		{"unknown", lo.Must(fixtures.Archive([]fixtures.ArchiveFile{{Name: "ride.gpx", Data: []byte(fixtures.GPXRecording)}})), ""},
	} {
		t.Run(example.name, func(t *testing.T) {
			result, _ := worker.DetectProvider(bulkhelpers.ArchiveReader(example.data))
			assert.Equal(t, example.expected, result)
		})
	}
}
