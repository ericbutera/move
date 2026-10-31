package archive_test

import (
	"testing"

	bulkhelpers "github.com/ericbutera/move/internal/test/helpers/bulk"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestGarminResumesTheCommittedNestedMemberOffset(t *testing.T) {
	names := bulkhelpers.ScanAfterCrash(t, "garmin")
	assert.Equal(t, [2]int{130, 130}, [2]int{len(names), len(lo.Uniq(names))})
}
