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
	EditBuilder(context.Context, uuid.UUID, models.SegmentRequest) (models.SegmentBuilder, error)
	BuilderOrigin(context.Context, uuid.UUID, uuid.UUID) (segment.BuilderSource, error)
	Builder(context.Context, uuid.UUID, models.SegmentBuilderRequest) (models.SegmentBuilder, error)
	Crop(context.Context, uuid.UUID, models.CreateSegmentFromActivityRequest) ([]segment.BuilderPoint, error)
	Create(context.Context, uuid.UUID, segment.Definition) (segment.SavedSegment, error)
	FindPage(context.Context, uuid.UUID, models.SegmentListRequest) ([]segment.SavedSegment, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (segment.SavedSegment, error)
	Update(context.Context, uuid.UUID, models.UpdateSegmentRequest) (segment.SavedSegment, error)
}

type SegmentOriginals interface {
	WriteArtifact(context.Context, uuid.UUID, string, func(io.Writer) error) (activity.ObjectReference, error)
}

type SegmentScheduler interface {
	RebuildSegments(context.Context, segment.Reference) error
	DeleteSegment(context.Context, segment.Reference) error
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
	value, err := service.retainDefinition(ctx, owner, request)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	return service.saveDefinition(ctx, owner, value)
}

func (service *Segments) saveDefinition(ctx context.Context, owner uuid.UUID, value segment.Definition) (segment.SavedSegment, error) {
	saved, err := service.repository.Create(ctx, owner, value)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	if saved.ProcessingStatus == segment.ProcessingReady {
		return saved, nil
	}

	return service.enqueueRebuild(ctx, saved, saved.Reference(owner))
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
	saved, err := service.repository.Get(ctx, owner, id)
	if err != nil {
		return err
	}

	return service.scheduler.DeleteSegment(ctx, saved.Reference(owner))
}

func (service *Segments) retainDefinition(ctx context.Context, owner uuid.UUID, request models.SegmentUploadRequest) (segment.Definition, error) {
	value, err := segment.Decode(ctx, request.Filename, request.RawBody)
	if err != nil {
		return value, err
	}

	original, err := service.originals.WriteArtifact(ctx, owner, value.OriginalFilename, func(writer io.Writer) error {
		_, err := io.Copy(writer, bytes.NewReader(request.RawBody))

		return err
	})
	value.SourceURI, value.SHA256 = original.URI, original.SHA256

	return value, err
}
