package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type reprocessAccount struct {
	owner  uuid.UUID
	before time.Time
}

func (repository *reprocessAccount) UserReprocessCount(_ context.Context, owner uuid.UUID, before time.Time) (int, error) {
	repository.before = before
	if owner != repository.owner {
		return 0, activity.ErrNotFound
	}

	return 27, nil
}

type accountReprocessor struct {
	scope       activity.UserReprocessScope
	statusOwner uuid.UUID
}

func (engine *accountReprocessor) ReprocessUserActivities(_ context.Context, scope activity.UserReprocessScope) error {
	engine.scope = scope

	return nil
}

func (engine *accountReprocessor) UserReprocessStatus(_ context.Context, owner uuid.UUID) (activity.UserReprocessStatus, error) {
	engine.statusOwner = owner

	return activity.UserReprocessStatus{Status: "running"}, nil
}

func TestAdminReprocessFreezesAccountScopeAndRetainsActor(t *testing.T) {
	t.Parallel()

	actor, owner := uuid.New(), uuid.New()
	repository := &reprocessAccount{owner: owner}
	engine := &accountReprocessor{}
	service := services.NewUserReprocess(repository, engine)
	request := models.UserReprocessRequest{UserID: owner}
	require.NoError(t, service.Start(t.Context(), actor, request))
	require.Equal(t, owner, engine.scope.UserID)
	require.Equal(t, actor, engine.scope.RequestedBy)
	require.Equal(t, 27, engine.scope.Total)
	require.Equal(t, repository.before, engine.scope.Before)
	require.WithinDuration(t, time.Now(), engine.scope.Before, time.Second)
	status, err := service.Status(t.Context(), request)
	require.NoError(t, err)
	require.Equal(t, "running", status.Status)
	require.Equal(t, owner, engine.statusOwner)
}

func TestInvalidOrUnknownAccountNeverQueuesReprocessing(t *testing.T) {
	t.Parallel()

	engine := &accountReprocessor{}
	service := services.NewUserReprocess(&reprocessAccount{owner: uuid.New()}, engine)
	require.ErrorIs(t, service.Start(t.Context(), uuid.New(), models.UserReprocessRequest{}), models.ErrUserReprocessID)
	require.ErrorIs(t, service.Start(t.Context(), uuid.New(), models.UserReprocessRequest{UserID: uuid.New()}), activity.ErrNotFound)
	require.Equal(t, uuid.Nil, engine.scope.UserID)
}
