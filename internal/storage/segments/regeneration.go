package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

// RegenerationReferences resolves the complete selection before any task starts.
// Foreign or missing IDs reject the request instead of silently queuing a subset.
func (repository *Repository) RegenerationReferences(ctx context.Context, owner uuid.UUID, ids []uuid.UUID) ([]segment.Reference, error) {
	if owner == uuid.Nil || len(ids) == 0 || len(ids) > segment.MaxRegenerationSegments {
		return nil, segment.ErrInvalidReference
	}

	rows, err := repository.client.Segment.Query().Where(row.UserPidEQ(owner), row.IDIn(ids...)).
		Select(row.FieldID, row.FieldUserPid, row.FieldSha256, row.FieldCreatedAt).Order(row.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}

	if len(rows) != len(ids) {
		return nil, segment.ErrNotFound
	}

	references := make([]segment.Reference, 0, len(rows))
	for _, saved := range rows {
		references = append(references, segment.Reference{ID: saved.ID, UserID: saved.UserPid, SHA256: saved.Sha256, CreatedAt: saved.CreatedAt, Rematch: true})
	}

	return references, nil
}
