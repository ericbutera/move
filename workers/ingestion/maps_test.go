package ingestion_test

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type previewProjection struct{ mock.Mock }

func (preview *previewProjection) Ready(ctx context.Context, reference activity.Reference) (bool, error) {
	result := preview.Called(ctx, reference)

	return result.Bool(0), result.Error(1)
}

func (preview *previewProjection) Prepare(ctx context.Context, reference activity.Reference) error {
	return preview.Called(ctx, reference).Error(0)
}

func previewFixture(t *testing.T) (*ingestion.Activities, *previewProjection, activity.Reference) {
	t.Helper()

	preview := &previewProjection{}
	preview.Test(t)
	t.Cleanup(func() { preview.AssertExpectations(t) })

	return &ingestion.Activities{Previews: preview}, preview, activity.Reference{ID: uuid.New()}
}

func TestPreviewReusesSavedImages(t *testing.T) {
	t.Parallel()
	steps, preview, reference := previewFixture(t)
	preview.On("Ready", mock.Anything, reference).Return(true, nil).Once()
	require.NoError(t, steps.CreatePreviewImage(t.Context(), reference))
}

func TestPreviewCreatesMissingImages(t *testing.T) {
	t.Parallel()
	steps, preview, reference := previewFixture(t)
	preview.On("Ready", mock.Anything, reference).Return(false, nil).Once()
	preview.On("Prepare", mock.Anything, reference).Return(nil).Once()
	require.NoError(t, steps.CreatePreviewImage(t.Context(), reference))
}

func TestExplicitPreviewRebuildRendersAgain(t *testing.T) {
	t.Parallel()
	steps, preview, reference := previewFixture(t)
	preview.On("Prepare", mock.Anything, reference).Return(nil).Once()
	require.NoError(t, steps.RebuildPreviewImage(t.Context(), reference))
}

func TestPreviewReadFailureAvoidsRendering(t *testing.T) {
	t.Parallel()
	steps, preview, reference := previewFixture(t)
	failure := io.ErrUnexpectedEOF
	preview.On("Ready", mock.Anything, reference).Return(false, failure).Once()
	require.ErrorIs(t, steps.CreatePreviewImage(t.Context(), reference), failure)
}
