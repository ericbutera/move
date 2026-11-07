package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type adminActionRepository struct {
	adminListRepository

	owner, activityID uuid.UUID
}

func (repository *adminActionRepository) User(context.Context, uuid.UUID) (models.AdminUser, error) {
	return models.AdminUser{ID: repository.owner, UserID: 42, Name: "Rider"}, nil
}

func (repository *adminActionRepository) Activity(context.Context, uuid.UUID) (models.AdminActivity, error) {
	return models.AdminActivity{ID: repository.activityID, UserID: repository.owner, Title: "Morning ride"}, nil
}

func (repository *adminActionRepository) UpdateUser(_ context.Context, request models.AdminUpdateUserRequest) (models.AdminUser, error) {
	return models.AdminUser{ID: request.ID, IsAdmin: request.Body.IsAdmin, Disabled: request.Body.Disabled}, nil
}

func (repository *adminActionRepository) UpdateFlag(_ context.Context, request models.AdminFlagRequest) (models.AdminFlag, error) {
	return models.AdminFlag{Key: request.Key, Enabled: request.Body.Enabled}, nil
}

type adminActionJobs struct {
	calls             int
	owner, activityID uuid.UUID
}

func (jobs *adminActionJobs) Reprocess(_ context.Context, owner, id uuid.UUID) error {
	jobs.calls++

	jobs.owner, jobs.activityID = owner, id

	return nil
}

func (jobs *adminActionJobs) Rebuild(ctx context.Context, owner, id uuid.UUID) error {
	return jobs.Reprocess(ctx, owner, id)
}

func (jobs *adminActionJobs) Delete(ctx context.Context, owner, id uuid.UUID) error {
	return jobs.Reprocess(ctx, owner, id)
}

type adminActionStrava struct{ target auth.User }

func (strava *adminActionStrava) Disconnect(_ context.Context, target auth.User) error {
	strava.target = target

	return nil
}

func TestAdminDetailAndActionsUseServicesAndSavedIdentities(t *testing.T) {
	t.Parallel()

	repository := &adminActionRepository{owner: uuid.New(), activityID: uuid.New()}

	jobs, strava := &adminActionJobs{}, &adminActionStrava{}

	server := adminServer(services.NewAdmin(repository, jobs, strava, nil), "admin")

	userPath, activityPath := "/users/"+repository.owner.String(), "/activities/"+repository.activityID.String()

	cases := []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, userPath, "", http.StatusOK},
		{http.MethodGet, activityPath, "", http.StatusOK},
		{http.MethodPatch, userPath, `{"is_admin":true,"disabled":false}`, http.StatusOK},
		{http.MethodPatch, "/feature-flags/existing", `{"enabled":true}`, http.StatusOK},
		{http.MethodPost, activityPath + "/reprocess", "", http.StatusAccepted},
		{http.MethodPost, activityPath + "/rebuild", "", http.StatusAccepted},
		{http.MethodDelete, activityPath, "", http.StatusNoContent},
		{http.MethodDelete, "/integrations/strava" + userPath, "", http.StatusNoContent},
	}

	for _, item := range cases {
		result := adminRequest(t, server, item.method, item.path, item.body, "fixture")

		require.Equal(t, item.status, result.Code, result.Body.String())

		require.Equal(t, "no-store", result.Header().Get("Cache-Control"))
	}

	require.Equal(t, 3, jobs.calls)

	require.Equal(t, repository.owner, jobs.owner)

	require.Equal(t, repository.activityID, jobs.activityID)

	require.Equal(t, repository.owner.String(), strava.target.PID)

	require.Equal(t, 42, strava.target.ID)
}
