package files_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestActivityExtractsActivityMetadataAndResolvesItsLocality(t *testing.T) {
	examples, _ := fixtures.ActivityExamples()
	examples = append(examples, fixtures.New(fixtures.DefaultSeed).HistoricalActivity())

	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, source := helpers.ActivityParser(t, example.Data)
			metadata, _ := parser.ExtractMetadata(t.Context(), source)
			assert.Equal(t, example.Expected, metadata)
		})
	}
}
