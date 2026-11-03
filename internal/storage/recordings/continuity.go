package recordings

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func summarizeSaved(ctx context.Context, client *ent.Client, value *activity.Recording, id uuid.UUID) error {
	decisions, err := readSampleDecisions(ctx, client, id)
	if err != nil {
		return err
	}

	return recording.SummarizeProjected(value, decisions)
}
