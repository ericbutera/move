package fitness

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
	dayrow "github.com/ericbutera/move/internal/storage/ent/fitnessday"
	staterow "github.com/ericbutera/move/internal/storage/ent/fitnessstate"
	"github.com/google/uuid"
)

// History locks saved publication state before its rows. GET never derives or enqueues.
func (repository *Repository) History(ctx context.Context, owner uuid.UUID, request models.FitnessRequest,
	now time.Time,
) (models.FitnessHistory, error) {
	start, end, err := request.Bounds(now)
	if err != nil {
		return models.FitnessHistory{}, err
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return models.FitnessHistory{}, err
	}

	result, err := readHistory(ctx, tx.Client(), owner, start, end)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func readHistory(ctx context.Context, client *ent.Client, owner uuid.UUID, start, end time.Time,
) (models.FitnessHistory, error) {
	result := models.FitnessHistory{
		Points: []fitness.Day{}, FitnessWindowDays: int(fitness.FitnessDays), FatigueWindowDays: int(fitness.FatigueDays),
	}
	state, err := client.FitnessState.Query().Where(staterow.IDEQ(owner)).ForShare().Only(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return result, err
	}

	if state != nil {
		applyHistoryState(state, end, &result)
	}

	// An open start means All time; read one extra row to detect overflow without truncation.
	query := client.FitnessDay.Query().Where(dayrow.UserPidEQ(owner), dayrow.DayLTE(end))
	if !start.IsZero() {
		query.Where(dayrow.DayGTE(start))
	}

	rows, err := query.Order(ent.Asc(dayrow.FieldDay)).Limit(models.MaxFitnessHistoryPoints + 1).All(ctx)
	if err != nil {
		return result, err
	}

	if len(rows) > models.MaxFitnessHistoryPoints {
		return result, models.ErrFitnessHistoryLimit
	}

	for _, row := range rows {
		result.Points = append(result.Points, savedDay(row))
	}

	return result, nil
}

func applyHistoryState(state *ent.FitnessState, end time.Time, result *models.FitnessHistory) {
	result.LastError = state.LastError
	result.Pending = state.DirtyFrom != nil || state.ThroughDay == nil || state.ThroughDay.Before(end)

	if state.ThroughDay != nil {
		result.ThroughDay = new(state.ThroughDay.Format(time.DateOnly))
	}
}

func savedDay(row *ent.FitnessDay) fitness.Day {
	return fitness.Day{
		Date: row.Day.Format(time.DateOnly), TrainingLoad: row.TrainingLoad,
		ActivityCount: row.ActivityCount, EstimatedCount: row.EstimatedCount,
		Fitness: row.Fitness, Fatigue: row.Fatigue, Form: row.Form,
	}
}
