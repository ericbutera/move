package importer_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
)

func TestPublicationDecidesFromDuplicatesAndPermission(t *testing.T) {
	for _, example := range fixtures.New(fixtures.DefaultSeed).PublicationDecisions() {
		t.Run(example.Name, func(t *testing.T) {
			result := importer.DecidePublication(example.Command, example.Duplicates)
			assert.Equal(t, example.Expected, result)
		})
	}
}
