package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
)

func TestImportSavesNewActivitiesAndIgnoresDuplicates(t *testing.T) {
	for _, example := range fixtures.New(fixtures.DefaultSeed).ImportDecisions() {
		t.Run(example.Name, func(t *testing.T) {
			result := activities.DecideImport(example.Command, example.Duplicates)
			assert.Equal(t, example.Expected, result)
		})
	}
}
