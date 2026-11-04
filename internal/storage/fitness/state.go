package fitness

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
	staterow "github.com/ericbutera/move/internal/storage/ent/fitnessstate"
	"github.com/google/uuid"
)

func lockState(ctx context.Context, client *ent.Client, owner uuid.UUID) (*ent.FitnessState, error) {
	err := client.FitnessState.Create().SetID(owner).
		OnConflict(sql.ConflictColumns(staterow.FieldID)).Ignore().Exec(ctx)
	if err != nil {
		return nil, err
	}

	return client.FitnessState.Query().Where(staterow.IDEQ(owner)).ForUpdate().Only(ctx)
}

// markDirty runs in the source mutation's transaction, preserving the earliest outstanding change.
func markDirty(ctx context.Context, client *ent.Client, owner uuid.UUID, day time.Time) error {
	state, err := lockState(ctx, client, owner)
	if err != nil {
		return err
	}

	dirtyFrom := fitness.UTCDate(day)

	if state.DirtyFrom != nil && state.DirtyFrom.Before(dirtyFrom) {
		dirtyFrom = *state.DirtyFrom
	}

	return client.FitnessState.UpdateOneID(owner).SetDirtyFrom(dirtyFrom).ClearLastError().Exec(ctx)
}

func publicationStart(state *ent.FitnessState, today time.Time) time.Time {
	if state.DirtyFrom != nil {
		return *state.DirtyFrom
	}

	if state.ThroughDay != nil {
		return state.ThroughDay.AddDate(0, 0, 1)
	}

	return today
}
