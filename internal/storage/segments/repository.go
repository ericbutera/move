// Package segments persists owner-scoped segment definitions without scheduling matching.
package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

// Create publishes immutable geometry atomically and preserves existing edits on retry.
func (repository *Repository) Create(ctx context.Context, owner uuid.UUID,
	value segment.Definition,
) (segment.SavedSegment, error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	if err := createDefinition(ctx, tx.Client(), owner, value); err != nil {
		return segment.SavedSegment{}, errors.Join(err, tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return segment.SavedSegment{}, err
	}

	id, err := repository.client.Segment.Query().Where(row.UserPidEQ(owner), row.Sha256EQ(value.SHA256)).OnlyID(ctx)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	return repository.Get(ctx, owner, id)
}

func (repository *Repository) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateSegmentRequest,
) (segment.SavedSegment, error) {
	update := repository.client.Segment.Update().Where(row.UserPidEQ(owner), row.IDEQ(request.ID))
	if request.Body.Title != nil {
		update.SetTitle(*request.Body.Title)
	}

	if request.Body.Mode != nil {
		update.SetMode(*request.Body.Mode)
	}

	if request.Body.Starred != nil {
		update.SetStarred(*request.Body.Starred)
	}

	count, err := update.Save(ctx)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	if count == 0 {
		return segment.SavedSegment{}, segment.ErrNotFound
	}

	return repository.Get(ctx, owner, request.ID)
}

func (repository *Repository) Get(ctx context.Context, owner, id uuid.UUID) (segment.SavedSegment, error) {
	saved, err := repository.client.Segment.Query().Where(row.UserPidEQ(owner), row.IDEQ(id)).
		Select(summaryFields()...).Only(ctx)
	if ent.IsNotFound(err) {
		return segment.SavedSegment{}, segment.ErrNotFound
	}

	if err != nil {
		return segment.SavedSegment{}, err
	}

	result := []segment.SavedSegment{summary(saved)}
	if err := repository.decorate(ctx, owner, result); err != nil {
		return segment.SavedSegment{}, err
	}

	return result[0], nil
}

func summaryFields() []string {
	return []string{
		row.FieldID, row.FieldTitle, row.FieldMode, row.FieldStarred, row.FieldOriginalFilename,
		row.FieldSha256, row.FieldFormat, row.FieldDistanceMeters, row.FieldElevationChangeM, row.FieldAverageGradePercent, row.FieldCreatedAt, row.FieldProcessingStatus,
	}
}

func summary(value *ent.Segment) segment.SavedSegment {
	return segment.SavedSegment{
		SourceSHA256:     value.Sha256,
		ProcessingStatus: segment.ProcessingStatus(value.ProcessingStatus),
		ID:               value.ID, Title: value.Title, Mode: value.Mode, Starred: value.Starred,
		OriginalFilename: value.OriginalFilename, Format: value.Format,
		DistanceMeters: value.DistanceMeters, CreatedAt: value.CreatedAt,
		ElevationChangeM: value.ElevationChangeM, AverageGradePercent: value.AverageGradePercent,
	}
}
