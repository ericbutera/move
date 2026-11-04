package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type climbRepository struct {
	services.ActivityRepository

	owner   uuid.UUID
	request models.ClimbRouteRequest
	route   activity.Route
}

func (repository *climbRepository) ClimbRoute(_ context.Context, owner uuid.UUID,
	request models.ClimbRouteRequest,
) (activity.Route, error) {
	repository.owner, repository.request = owner, request

	return repository.route, nil
}

func TestClimbRouteServicePassesAuthenticatedOwnerAndSavedWindow(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	request := models.ClimbRouteRequest{ID: uuid.New(), ClimbID: uuid.New()}
	repository := &climbRepository{route: activity.NewRouteDisplay(0, 0)}
	result, err := services.NewActivities(repository).ClimbRoute(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, request, repository.request)
	require.Equal(t, repository.route, result)
}
