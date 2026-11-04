package services

import (
	"bytes"
	"context"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentRepository interface {
	Create(context.Context, uuid.UUID, segment.Definition) (segment.SavedSegment, error)
	FindPage(context.Context, uuid.UUID, models.SegmentListRequest) ([]segment.SavedSegment, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (segment.SavedSegment, error)
	Update(context.Context, uuid.UUID, models.UpdateSegmentRequest) (segment.SavedSegment, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type SegmentOriginals interface {
	WriteArtifact(context.Context, uuid.UUID, string, func(io.Writer) error) (activity.ObjectReference, error)
}

type SegmentScheduler interface {
	RebuildSegments(context.Context, uuid.UUID, uuid.UUID) error
	RefreshActivityAchievements(context.Context, uuid.UUID) error
}

// Segments retains fixed definitions and schedules matching of selected history.
type Segments struct {
	repository SegmentRepository
	originals  SegmentOriginals
	scheduler  SegmentScheduler
}

func NewSegments(repository SegmentRepository, originals SegmentOriginals, scheduler SegmentScheduler) *Segments {
	return &Segments{repository: repository, originals: originals, scheduler: scheduler}
}

func (service *Segments) Upload(ctx context.Context, owner uuid.UUID,
	request models.SegmentUploadRequest,
) (segment.SavedSegment, error) {
	value, err := segment.Decode(ctx, request.Filename, request.RawBody)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	original, err := service.originals.WriteArtifact(ctx, owner, value.OriginalFilename, func(writer io.Writer) error {
		_, writeErr := io.Copy(writer, bytes.NewReader(request.RawBody))

		return writeErr
	})
	if err != nil {
		return segment.SavedSegment{}, err
	}

	value.SourceURI, value.SHA256 = original.URI, original.SHA256

	saved, err := service.repository.Create(ctx, owner, value)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	if err := service.scheduler.RebuildSegments(ctx, owner, saved.ID); err != nil {
		return segment.SavedSegment{}, err
	}

	return saved, nil
}

func (service *Segments) List(ctx context.Context, owner uuid.UUID,
	request models.SegmentListRequest,
) ([]segment.SavedSegment, error) {
	return service.repository.FindPage(ctx, owner, request)
}

func (service *Segments) Get(ctx context.Context, owner, id uuid.UUID) (segment.SavedSegment, error) {
	return service.repository.Get(ctx, owner, id)
}

func (service *Segments) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateSegmentRequest,
) (segment.SavedSegment, error) {
	return service.repository.Update(ctx, owner, request)
}

func (service *Segments) Delete(ctx context.Context, owner, id uuid.UUID) error {
	if err := service.repository.Delete(ctx, owner, id); err != nil {
		return err
	}

	return service.scheduler.RefreshActivityAchievements(ctx, owner)
}
