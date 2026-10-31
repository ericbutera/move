package files_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestActivityExtractsActivityMetadataAndResolvesItsLocality(t *testing.T) {
	examples, _ := fixtures.ActivityExamples()
	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.ActivityParser(t, example.Data)
			metadata, _ := parser.ExtractMetadata(t.Context(), source)
			assert.Equal(t, example.Expected, metadata)
		})
	}
}

func TestActivityDateSupportsNativeFormats(t *testing.T) {
	examples, _ := fixtures.ActivityExamples()
	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			date, _ := files.ActivityDate(t.Context(), example.Data)
			assert.Equal(t, example.Expected.Start, date)
		})
	}
}
