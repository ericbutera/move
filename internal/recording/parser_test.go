package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestRecordingExtractsActivityMetadataAndResolvesItsLocality(t *testing.T) {
	examples, _ := fixtures.RecordingExamples()
	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.RecordingParser(t, example.Data)
			metadata, _ := parser.Extract(t.Context(), source)
			assert.Equal(t, example.Expected, metadata)
		})
	}
}

func TestStravaArchiveJSONUsesTheNormalMetadataExtractor(t *testing.T) {
	parser, source := helpers.RecordingParser(t, []byte(fixtures.StravaPhoneActivity))
	source.Filename = "phone.strava.json"
	metadata, _ := parser.Extract(t.Context(), source)
	assert.Equal(t, fixtures.StravaArchiveMetadata(), metadata)
}
