package services_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAdminCanChangeAnotherUsersAccess(t *testing.T) {
	t.Parallel()

	repository := &adminRepository{user: models.AdminUser{ID: uuid.New()}}

	service := services.NewAdmin(repository, nil, nil, nil)

	request := models.AdminUpdateUserRequest{ID: repository.user.ID, Body: models.AdminUserPatch{IsAdmin: true, Disabled: true}}

	result, err := service.UpdateUser(t.Context(), uuid.New(), request)

	require.NoError(t, err)

	require.True(t, result.IsAdmin)

	require.True(t, result.Disabled)

	require.True(t, repository.updated)
}

func TestAdminCannotRemoveTheirOwnAccess(t *testing.T) {
	t.Parallel()

	actor := uuid.New()

	for _, patch := range []models.AdminUserPatch{{IsAdmin: false}, {IsAdmin: true, Disabled: true}} {
		repository := &adminRepository{}

		service := services.NewAdmin(repository, nil, nil, nil)

		request := models.AdminUpdateUserRequest{ID: actor, Body: patch}

		_, err := service.UpdateUser(t.Context(), actor, request)

		require.ErrorIs(t, err, models.ErrAdminSelfAccess)

		require.False(t, repository.updated)
	}
}

func TestAdminActionsUseTheSavedActivityOwner(t *testing.T) {
	t.Parallel()

	repository := &adminRepository{activity: models.AdminActivity{ID: uuid.New(), UserID: uuid.New()}}

	jobs := &adminJobs{}

	service := services.NewAdmin(repository, jobs, nil, nil)

	require.NoError(t, service.ReprocessActivity(t.Context(), repository.activity.ID))

	require.NoError(t, service.RebuildActivity(t.Context(), repository.activity.ID))

	require.NoError(t, service.DeleteActivity(t.Context(), repository.activity.ID))

	require.Equal(t, []string{"reprocess", "rebuild", "delete"}, jobs.calls)

	require.Equal(t, repository.activity.UserID, jobs.owner)

	require.Equal(t, repository.activity.ID, jobs.id)

	repository.failure = models.ErrAdminNotFound

	require.ErrorIs(t, service.ReprocessActivity(t.Context(), uuid.New()), models.ErrAdminNotFound)

	require.ErrorIs(t, service.RebuildActivity(t.Context(), uuid.New()), models.ErrAdminNotFound)

	require.ErrorIs(t, service.DeleteActivity(t.Context(), uuid.New()), models.ErrAdminNotFound)

	require.Len(t, jobs.calls, 3)
}

func TestAdminDisconnectUsesTheExistingAccountService(t *testing.T) {
	t.Parallel()

	repository := &adminRepository{user: models.AdminUser{ID: uuid.New(), UserID: 42, Name: "Rider"}}

	strava := &adminStrava{}

	service := services.NewAdmin(repository, nil, strava, nil)

	require.NoError(t, service.DisconnectStrava(t.Context(), repository.user.ID))

	require.Equal(t, 42, strava.user.ID)

	require.Equal(t, repository.user.ID.String(), strava.user.PID)

	repository.failure = models.ErrAdminNotFound

	require.ErrorIs(t, service.DisconnectStrava(t.Context(), uuid.New()), models.ErrAdminNotFound)

	require.Equal(t, 1, strava.calls)
}
