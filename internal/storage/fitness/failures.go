package fitness

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/fitness"
	staterow "github.com/ericbutera/move/internal/storage/ent/fitnessstate"
	"github.com/google/uuid"
)

func (repository *Repository) RecordRebuildFailure(ctx context.Context, owner uuid.UUID, message string) error {
	create := repository.client.FitnessState.Create().SetID(owner).SetDirtyFrom(fitness.UTCDate(time.Now()))

	if message != "" {
		create.SetLastError(message)
	}

	update := create.OnConflict(sql.ConflictColumns(staterow.FieldID))

	if message == "" {
		return update.ClearLastError().Exec(ctx)
	}

	return update.SetLastError(message).Exec(ctx)
}
