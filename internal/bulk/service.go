package bulk

import (
	"context"
	"path/filepath"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Submitter interface {
	Start(context.Context, Job) (string, error)
}
type CompletedArchive interface {
	Complete(context.Context, Key) error
}
type Service struct {
	repository Repository
	submitter  Submitter
	store      CompletedArchive
}

func NewService(repository Repository, submitter Submitter, store CompletedArchive) *Service {
	return &Service{repository: repository, submitter: submitter, store: store}
}

func (service *Service) Create(ctx context.Context, owner uuid.UUID, provider Provider, filename string) (Job, error) {
	if owner == uuid.Nil {
		return Job{}, ErrNotFound
	}

	if len(filename) > 255 || provider != Garmin && provider != Strava {
		return Job{}, ErrProvider
	}

	filename = filepath.Base(filename)
	if filename == "." || filename == "" {
		filename = "export"
	}

	job := Job{ID: uuid.New(), OwnerID: owner, Provider: provider, Filename: filename, Status: Uploading}

	return job, service.repository.Create(ctx, job)
}

// Start accepts work without changing progress; the accepted workflow owns its state transitions.
func (service *Service) Start(ctx context.Context, key Key) (string, error) {
	job, err := service.repository.Job(ctx, key)
	if err != nil {
		return "", err
	}

	if err = service.store.Complete(ctx, key); err != nil {
		return "", err
	}

	return service.submitter.Start(ctx, job)
}

func (service *Service) Progress(ctx context.Context, key Key) (Progress, error) {
	return service.repository.Progress(ctx, key)
}

func (service *Service) History(
	ctx context.Context, owner uuid.UUID, params pagination.Params,
) (pagination.Page[Progress], error) {
	return pagination.FetchPage(ctx, params, pagination.PageQuery[Progress]{
		Count: func(ctx context.Context) (int, error) { return service.repository.Count(ctx, owner) },
		Fetch: func(ctx context.Context, params pagination.Params) ([]Progress, error) {
			return service.repository.List(ctx, owner, params)
		},
	})
}

func (service *Service) Items(ctx context.Context, key Key, params pagination.Params) (pagination.Page[Item], error) {
	if _, err := service.repository.Job(ctx, key); err != nil {
		return pagination.Page[Item]{}, err
	}

	return pagination.FetchPage(ctx, params, pagination.PageQuery[Item]{
		Count: func(ctx context.Context) (int, error) { return service.repository.CountItems(ctx, key) },
		Fetch: func(ctx context.Context, params pagination.Params) ([]Item, error) {
			return service.repository.Items(ctx, key, params)
		},
	})
}
