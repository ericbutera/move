package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestXMLKeepsActivityMetadataSeparateFromDocumentAndExtensionFields(t *testing.T) {
	for _, example := range fixtures.XMLMetadataExamples() {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.RecordingParser(t, example.Data)
			metadata, err := parser.Extract(t.Context(), source)
			require.NoError(t, err)
			assert.Equal(t, example.Expected, metadata)
		})
	}
}

func TestTCXLapsUseTheirOwnStartTimes(t *testing.T) {
	example := fixtures.MultipleLapTCX()
	parser, source := helpers.RecordingParser(t, example.Data)
	metadata, err := parser.Extract(t.Context(), source)
	require.NoError(t, err)
	assert.Equal(t, example.Expected, metadata)
}

// Invented lap timing would corrupt saved intervals and duplicate decisions.
func TestTCXRejectsLapsWithoutIndependentStartTimes(t *testing.T) {
	for _, example := range fixtures.TCXLapsWithoutStartTimes() {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.RecordingParser(t, example.Data)
			_, err := parser.Extract(t.Context(), source)
			require.ErrorIs(t, err, importer.ErrInvalidSource)
		})
	}
}
