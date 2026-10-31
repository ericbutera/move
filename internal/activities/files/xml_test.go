package files_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestXMLKeepsActivityMetadataSeparateFromDocumentAndExtensionFields(t *testing.T) {
	for _, example := range fixtures.XMLMetadataExamples() {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.ActivityParser(t, example.Data)
			metadata, _ := parser.ExtractMetadata(t.Context(), source)

			assert.Equal(t, example.Expected, metadata)
		})
	}
}

func TestTCXLapsUseTheirOwnStartTimes(t *testing.T) {
	example := fixtures.MultipleLapTCX()
	parser, source := helpers.ActivityParser(t, example.Data)
	metadata, _ := parser.ExtractMetadata(t.Context(), source)

	assert.Equal(t, example.Expected, metadata)
}
