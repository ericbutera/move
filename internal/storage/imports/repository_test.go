package imports_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

// Different source hashes for the same interval race under one owner; only one activity may be published.
func TestConcurrentImportsPublishOneActivityAndRejectTheOther(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	first, second := setup.Publication(t), setup.Publication(t)
	results := setup.PublishConcurrently(t, first, second)
	assert.ElementsMatch(t, []string{importer.Imported, importer.RejectedDuplicate}, []string{results[0].Status, results[1].Status})
}
