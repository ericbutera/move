package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
)

// Matching includes nearby endpoints and contained activities, while adjacent activities and other sports stay separate.
func TestDuplicateMatchingUsesOverlapWindowContainmentAndSport(t *testing.T) {
	for _, example := range fixtures.DuplicateTimings() {
		t.Run(example.Name, func(t *testing.T) {
			assert.Equal(t, example.Duplicate, activities.DuplicateReason(example.Incoming, example.Existing) != "")
		})
	}
}
