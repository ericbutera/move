package fitness

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
)

// loadMatches makes retries and late archive analysis harmless after history publication.
func loadMatches(ctx context.Context, client *ent.Client, reference activity.Reference, load *fitness.Load,
) (bool, error) {
	saved, err := client.ActivityLoad.Get(ctx, reference.ID)

	if ent.IsNotFound(err) {
		return load == nil, nil
	}

	if err != nil {
		return false, err
	}

	if load == nil {
		return false, nil
	}

	return saved.UserPid == reference.UserID && saved.RecordingID == reference.RecordingID &&
		saved.RecordingSha256 == reference.SHA256 && saved.Day.Equal(load.Day) &&
		saved.TrainingLoad == load.Value && saved.Method == load.Method, nil
}
