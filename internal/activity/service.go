package activity

import (
	"context"

	"github.com/google/uuid"
)

// ReadRepository supplies saved rows and owner-scoped recording selection.
type ReadRepository interface {
	FindPage(context.Context, uuid.UUID, ListRequest) ([]Saved, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (Saved, error)
	SelectedRecording(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error)
	RouteParts(context.Context, uuid.UUID) (Route, error)
}

// Service owns activity read requests and authorization before reading route geometry.
type Service struct{ repository ReadRepository }

func NewService(repository ReadRepository) *Service { return &Service{repository: repository} }

func (service *Service) List(ctx context.Context, owner uuid.UUID, request PageRequest) (Page, error) {
	selection, err := request.Prepare()
	if err != nil {
		return Page{}, err
	}

	rows, err := service.repository.FindPage(ctx, owner, selection)
	if err != nil {
		return Page{}, err
	}

	return selection.Page(rows)
}

func (service *Service) Get(ctx context.Context, owner, id uuid.UUID) (Saved, error) {
	return service.repository.Get(ctx, owner, id)
}

func (service *Service) Route(ctx context.Context, owner, id uuid.UUID) (Route, error) {
	recordingID, err := service.repository.SelectedRecording(ctx, owner, id)
	if err != nil {
		return Route{}, err
	}

	return service.repository.RouteParts(ctx, recordingID)
}
