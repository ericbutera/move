package admin

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

// WorkflowUserNames enriches a single bounded execution page without per-row joins.
func (repository *Repository) WorkflowUserNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := repository.client.User.Query().Where(user.PidIn(ids...)).Select(user.FieldPid, user.FieldName).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		result[row.Pid] = row.Name
	}

	return result, nil
}
