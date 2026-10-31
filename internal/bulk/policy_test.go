package bulk_test

import (
	"testing"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/stretchr/testify/assert"
)

func TestFailureLimitAllowsExactlyTwoPercent(t *testing.T) {
	for _, example := range []struct {
		name          string
		total, failed int
		stops         bool
	}{
		{"exactly two percent", 50, 1, false},
		{"above two percent", 49, 1, true},
		{"small successful archive", 1, 0, false},
		{"second failure", 50, 2, true},
	} {
		t.Run(example.name, func(t *testing.T) {
			progress := bulk.Progress{Total: example.total, Failed: example.failed}
			assert.Equal(t, example.stops, progress.ExceedsFailureLimit())
		})
	}
}
