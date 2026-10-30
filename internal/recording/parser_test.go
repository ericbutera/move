package recording_test

import (
	"encoding/json"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FIT, TCX and GPX normalize times and resolve locality while excluding coordinates and sensor samples from output.
func TestRecordingExtractsOnlyActivityMetadata(t *testing.T) {
	examples, err := fixtures.RecordingExamples()
	require.NoError(t, err)

	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.RecordingParser(t, example.Data)
			metadata, parseErr := parser.Extract(t.Context(), source)
			require.NoError(t, parseErr)
			assert.Equal(t, example.Expected, metadata)
			payload, encodeErr := json.Marshal(metadata)
			require.NoError(t, encodeErr)

			for _, forbidden := range fixtures.PrivateRecordingFields() {
				assert.NotContains(t, string(payload), forbidden)
			}
		})
	}
}

// These cases protect identity: absent timezone and multiple activities cannot be guessed or merged.
func TestRecordingRejectsMissingTimezoneOrMultipleActivities(t *testing.T) {
	examples, err := fixtures.AmbiguousRecordings()
	require.NoError(t, err)

	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.RecordingParser(t, example.Data)
			_, parseErr := parser.Extract(t.Context(), source)
			require.ErrorIs(t, parseErr, importer.ErrInvalidSource)
		})
	}
}
