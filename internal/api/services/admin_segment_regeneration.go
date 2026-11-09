package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type AdminSegmentJobs interface {
	RegenerateSegments(context.Context, segment.Regeneration) (string, string, error)
}

func (service *AdminSegments) Regenerate(ctx context.Context, actor uuid.UUID, request models.AdminSegmentRegenerateRequest) (models.AdminSegmentRegenerateResult, error) {
	if err := validateSegmentSelection(actor, request.Body.IDs); err != nil {
		return models.AdminSegmentRegenerateResult{}, err
	}

	if _, err := service.users.User(ctx, request.ID); err != nil {
		return models.AdminSegmentRegenerateResult{}, err
	}

	references, err := service.repository.RegenerationReferences(ctx, request.ID, request.Body.IDs)
	if err != nil {
		return models.AdminSegmentRegenerateResult{}, err
	}

	if len(references) != len(request.Body.IDs) {
		return models.AdminSegmentRegenerateResult{}, segment.ErrNotFound
	}

	state := segment.Regeneration{RequestedBy: actor, UserID: request.ID, Segments: references}
	if err := state.Validate(); err != nil {
		return models.AdminSegmentRegenerateResult{}, err
	}

	workflowID, runID, err := service.jobs.RegenerateSegments(ctx, state)
	if err != nil {
		return models.AdminSegmentRegenerateResult{}, err
	}

	return models.AdminSegmentRegenerateResult{
		Task: models.WorkflowReference{WorkflowID: workflowID, RunID: runID}, SegmentCount: len(references),
	}, nil
}

func validateSegmentSelection(actor uuid.UUID, ids []uuid.UUID) error {
	if actor == uuid.Nil || len(ids) == 0 || len(ids) > segment.MaxRegenerationSegments {
		return models.ErrAdminSegmentSelection
	}

	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || seen[id] {
			return models.ErrAdminSegmentSelection
		}

		seen[id] = true
	}

	return nil
}
