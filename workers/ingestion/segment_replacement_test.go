package ingestion_test

import (
	"context"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func (storage *segmentMutationStorage) Replace(ctx context.Context, reference segment.Reference, value segment.Definition) error {
	return storage.Called(ctx, reference, value).Error(0)
}

func TestSegmentReplacementReadsRetainedCrop(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	storage, steps := segmentMutationSteps(t)
	steps.Objects = &objects{raw: data}
	reference := segment.Reference{Replacement: &segment.Replacement{Original: activity.ObjectReference{URI: "file:///crop.gpx", SHA256: "saved-hash"}}}
	storage.On("Replace", mock.Anything, reference, mock.MatchedBy(func(value segment.Definition) bool {
		return value.SHA256 == "saved-hash" && value.SourceURI == "file:///crop.gpx" && value.Builder != nil && len(value.Points) == 3
	})).Return(nil).Once()
	require.NoError(t, steps.ApplySegmentReplacement(t.Context(), reference))
}
