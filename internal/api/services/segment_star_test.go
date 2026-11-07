package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type starRepository struct {
	services.SegmentRepository

	owner   uuid.UUID
	request models.SegmentStarRequest
}

func (repository *starRepository) SetStar(_ context.Context, owner uuid.UUID, request models.SegmentStarRequest) (models.SegmentStar, error) {
	repository.owner, repository.request = owner, request

	return models.SegmentStar{ID: request.ID, Starred: request.Body.Starred}, nil
}

func TestStarringUsesTheAuthenticatedRiderWithoutRebuildingDefinitions(t *testing.T) {
	t.Parallel()

	repository := &starRepository{}

	service := services.NewSegments(repository, nil, nil)

	owner := uuid.New()

	request := models.SegmentStarRequest{ID: uuid.New()}

	for _, starred := range []bool{true, false} {
		request.Body.Starred = starred

		result, err := service.SetStar(t.Context(), owner, request)

		require.NoError(t, err)

		require.Equal(t, owner, repository.owner)

		require.Equal(t, request, repository.request)

		require.Equal(t, starred, result.Starred)
	}
}
