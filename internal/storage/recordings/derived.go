package recordings

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	row "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

// DerivedInput reads full native observations and their saved decisions for worker outputs only.
// Serving code must read the bounded projections instead.
func (repository *Repository) DerivedInput(ctx context.Context, owner, id uuid.UUID,
) (activity.Recording, []recording.SampleDecision, error) {
	header, err := repository.client.Recording.Query().Where(row.IDEQ(id), row.UserPidEQ(owner),
		row.StageEQ(activity.RecordingComplete), row.SchemaVersionEQ(activity.SchemaVersion),
		row.ParserVersionEQ(activity.ParserVersion), row.ContinuityVersionEQ(recording.ContinuityVersion)).Only(ctx)
	if err != nil {
		return activity.Recording{}, nil, err
	}

	value, _, err := repository.Read(ctx, activity.Import(fromHeader(header).Source), id.String())
	if err != nil {
		return activity.Recording{}, nil, err
	}

	decisions, err := readSampleDecisions(ctx, repository.client, id)

	return value, decisions, err
}
