package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	loadrow "github.com/ericbutera/move/internal/storage/ent/activityload"
	"github.com/google/uuid"
)

// addLoads reads one bounded batch of published facts without estimating on GET.
func (repository *Repository) addLoads(ctx context.Context,
	summaries []activity.Saved, references []activity.Reference,
) error {
	if len(references) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(references))
	for _, reference := range references {
		ids = append(ids, reference.ID)
	}

	rows, err := repository.client.ActivityLoad.Query().Where(
		loadrow.UserPidEQ(references[0].UserID), loadrow.IDIn(ids...),
	).All(ctx)
	if err != nil {
		return err
	}

	applyLoads(summaries, references, rows)

	return nil
}

func applyLoads(summaries []activity.Saved, references []activity.Reference, rows []*ent.ActivityLoad) {
	byActivity := make(map[uuid.UUID]*ent.ActivityLoad, len(rows))
	for _, row := range rows {
		byActivity[row.ID] = row
	}

	for index, reference := range references {
		row := byActivity[reference.ID]
		if row == nil {
			continue
		}

		selected := activity.Reference{
			ID: row.ID, UserID: row.UserPid, RecordingID: row.RecordingID, SHA256: row.RecordingSha256,
		}
		if reference != selected {
			continue
		}

		summaries[index].RelativeEffort = new(row.TrainingLoad)
		summaries[index].RelativeEffortMethod = row.Method
	}
}
