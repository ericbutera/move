package segments

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/ent/segmentpreference"
	"github.com/ericbutera/move/internal/storage/segmentpreferences"
	"github.com/google/uuid"
)

func (repository *Repository) SetStar(ctx context.Context, owner uuid.UUID, request models.SegmentStarRequest) (models.SegmentStar, error) {
	found, err := repository.client.Segment.Query().Where(segmentrow.IDEQ(request.ID)).Exist(ctx)
	if err != nil {
		return models.SegmentStar{}, err
	}

	if !found {
		return models.SegmentStar{}, segment.ErrNotFound
	}

	err = repository.client.SegmentPreference.Create().SetUserPid(owner).SetSegmentID(request.ID).
		SetStarred(request.Body.Starred).OnConflictColumns(segmentpreference.FieldUserPid, segmentpreference.FieldSegmentID).
		UpdateNewValues().Exec(ctx)
	if err != nil {
		return models.SegmentStar{}, err
	}

	return models.SegmentStar{ID: request.ID, Starred: request.Body.Starred}, nil
}

func (repository *Repository) decorateStars(ctx context.Context, owner uuid.UUID, values []segment.SavedSegment) error {
	ids := make([]uuid.UUID, 0, len(values))

	for _, value := range values {
		ids = append(ids, value.ID)
	}

	stars, err := segmentpreferences.Stars(ctx, repository.client, owner, ids)
	if err != nil {
		return err
	}

	for index := range values {
		values[index].Starred = stars[values[index].ID]
	}

	return nil
}
