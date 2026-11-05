package fitness

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	loadrow "github.com/ericbutera/move/internal/storage/ent/activityload"
	dayrow "github.com/ericbutera/move/internal/storage/ent/fitnessday"
	"github.com/google/uuid"
)

// Publish rebuilds the dirty suffix from a saved seed, serializing on the owner's state row.
func (repository *Repository) Publish(ctx context.Context, owner uuid.UUID, now time.Time) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := publish(ctx, tx.Client(), owner, fitness.UTCDate(now)); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func publish(ctx context.Context, client *ent.Client, owner uuid.UUID, end time.Time) error {
	state, err := lockState(ctx, client, owner)
	if err != nil {
		return err
	}

	start := publicationStart(state, end)

	if start.After(end) {
		return nil
	}

	seed, err := previousDay(ctx, client, owner, start)
	if err != nil {
		return err
	}

	loads, err := dailyLoads(ctx, client, owner, start, end)
	if err != nil {
		return err
	}

	_, err = client.FitnessDay.Delete().Where(dayrow.UserPidEQ(owner), dayrow.DayGTE(start)).Exec(ctx)
	if err != nil {
		return err
	}

	if err := saveDays(ctx, client, owner, fitness.Advance(start, end, loads, seed)); err != nil {
		return err
	}

	return client.FitnessState.UpdateOneID(owner).ClearLastError().ClearDirtyFrom().SetThroughDay(end).Exec(ctx)
}

func previousDay(ctx context.Context, client *ent.Client, owner uuid.UUID, start time.Time) (fitness.Day, error) {
	row, err := client.FitnessDay.Query().Where(dayrow.UserPidEQ(owner), dayrow.DayLT(start)).
		Order(ent.Desc(dayrow.FieldDay)).First(ctx)

	if ent.IsNotFound(err) {
		return fitness.Day{}, nil
	}

	if err != nil {
		return fitness.Day{}, err
	}

	return savedDay(row), nil
}

func dailyLoads(ctx context.Context, client *ent.Client, owner uuid.UUID, start, end time.Time,
) (map[string]fitness.Day, error) {
	rows, err := client.ActivityLoad.Query().Where(loadrow.UserPidEQ(owner),
		loadrow.DayGTE(start), loadrow.DayLTE(end), currentSelection).All(ctx)
	if err != nil {
		return nil, err
	}

	result := map[string]fitness.Day{}

	for _, row := range rows {
		date := row.Day.Format(time.DateOnly)
		day := result[date]
		day.TrainingLoad += row.TrainingLoad
		day.ActivityCount++

		if row.Method == fitness.MethodDurationAssumption {
			day.EstimatedCount++
		}

		result[date] = day
	}

	return result, nil
}

// currentSelection correlates the saved fact with the exact undeleted selected source.
func currentSelection(selector *sql.Selector) {
	selected := sql.Table(activityrow.Table)
	selector.Join(selected).On(selector.C(loadrow.FieldID), selected.C(activityrow.FieldID)).Where(sql.And(
		sql.IsNull(selected.C(activityrow.FieldDeletedAt)),
		sql.ColumnsEQ(selector.C(loadrow.FieldRecordingID), selected.C(activityrow.FieldRecordingID)),
		sql.ColumnsEQ(selector.C(loadrow.FieldRecordingSha256), selected.C(activityrow.FieldRecordingSha256)),
	))
}

func saveDays(ctx context.Context, client *ent.Client, owner uuid.UUID, days []fitness.Day) error {
	const dailyWriteBatchSize = 500

	for offset := 0; offset < len(days); offset += dailyWriteBatchSize {
		batch := make([]*ent.FitnessDayCreate, 0, min(dailyWriteBatchSize, len(days)-offset))

		for _, day := range days[offset:min(offset+dailyWriteBatchSize, len(days))] {
			date, err := time.Parse(time.DateOnly, day.Date)
			if err != nil {
				return err
			}

			batch = append(batch, client.FitnessDay.Create().SetUserPid(owner).SetDay(date).
				SetTrainingLoad(day.TrainingLoad).SetActivityCount(day.ActivityCount).SetEstimatedCount(day.EstimatedCount).
				SetFitness(day.Fitness).SetFatigue(day.Fatigue).SetForm(day.Form))
		}

		if err := client.FitnessDay.CreateBulk(batch...).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
