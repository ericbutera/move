package services_test

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type adminRepository struct {
	services.AdminRepository

	user     models.AdminUser
	activity models.AdminActivity
	failure  error
	updated  bool
}

func (repository *adminRepository) User(context.Context, uuid.UUID) (models.AdminUser, error) {
	return repository.user, repository.failure
}

func (repository *adminRepository) Activity(context.Context, uuid.UUID) (models.AdminActivity, error) {
	return repository.activity, repository.failure
}

func (repository *adminRepository) UpdateUser(_ context.Context, request models.AdminUpdateUserRequest) (models.AdminUser, error) {
	repository.updated = true

	repository.user.IsAdmin = request.Body.IsAdmin

	repository.user.Disabled = request.Body.Disabled

	return repository.user, repository.failure
}

type adminJobs struct {
	owner, id uuid.UUID
	calls     []string
}

func (jobs *adminJobs) Reprocess(_ context.Context, owner, id uuid.UUID) error {
	jobs.owner, jobs.id = owner, id

	jobs.calls = append(jobs.calls, "reprocess")

	return nil
}

func (jobs *adminJobs) Rebuild(_ context.Context, owner, id uuid.UUID) error {
	jobs.owner, jobs.id = owner, id

	jobs.calls = append(jobs.calls, "rebuild")

	return nil
}

func (jobs *adminJobs) Delete(_ context.Context, owner, id uuid.UUID) error {
	jobs.owner, jobs.id = owner, id

	jobs.calls = append(jobs.calls, "delete")

	return nil
}

type adminStrava struct {
	user  auth.User
	calls int
}

func (strava *adminStrava) Disconnect(_ context.Context, user auth.User) error {
	strava.user = user
	strava.calls++

	return nil
}
