package services

import (
	"context"
	"strings"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type AdminSegmentRepository interface {
	RegenerationReferences(context.Context, uuid.UUID, []uuid.UUID) ([]segment.Reference, error)
	ExportSegments(context.Context, uuid.UUID, uuid.UUID) (segment.Collection, error)
	ImportDefinition(context.Context, uuid.UUID, segment.TransferEntry, segment.Definition) (segment.SavedSegment, bool, error)
}
type AdminSegmentUsers interface {
	User(context.Context, uuid.UUID) (models.AdminUser, error)
}

type AdminSegments struct {
	users      AdminSegmentUsers
	repository AdminSegmentRepository
	segments   *Segments
	jobs       AdminSegmentJobs
}

func NewAdminSegments(users AdminSegmentUsers, repository AdminSegmentRepository, segments *Segments, jobs AdminSegmentJobs) *AdminSegments {
	return &AdminSegments{users: users, repository: repository, segments: segments, jobs: jobs}
}

func (service *AdminSegments) Export(ctx context.Context, request models.AdminSegmentExportRequest) (segment.Collection, error) {
	if _, err := service.users.User(ctx, request.ID); err != nil {
		return segment.Collection{}, err
	}

	return service.repository.ExportSegments(ctx, request.ID, request.After)
}

func (service *AdminSegments) Import(ctx context.Context, request models.AdminSegmentImportRequest) (models.AdminSegmentImportResult, error) {
	if _, err := service.users.User(ctx, request.ID); err != nil {
		return models.AdminSegmentImportResult{}, err
	}

	data, err := request.Body.GPX()
	if err != nil {
		return models.AdminSegmentImportResult{}, err
	}

	value, err := service.segments.retainDefinition(ctx, request.ID, models.SegmentUploadRequest{Filename: "transferred-segment.gpx", RawBody: data})
	if err != nil {
		return models.AdminSegmentImportResult{}, err
	}

	value.Title, value.Mode = strings.TrimSpace(request.Body.Title), request.Body.Mode

	saved, skipped, err := service.repository.ImportDefinition(ctx, request.ID, request.Body, value)
	if err != nil {
		return models.AdminSegmentImportResult{}, err
	}

	if saved.ProcessingStatus != segment.ProcessingReady {
		if _, err := service.segments.enqueueRebuild(ctx, saved, saved.Reference(request.ID)); err != nil {
			return models.AdminSegmentImportResult{}, err
		}
	}

	status := "imported"
	if skipped {
		status = "skipped"
	}

	return models.AdminSegmentImportResult{ID: saved.ID, Status: status}, nil
}
