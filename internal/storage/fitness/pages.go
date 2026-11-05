package fitness

import (
	"context"
	"math"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	loadrow "github.com/ericbutera/move/internal/storage/ent/activityload"
	staterow "github.com/ericbutera/move/internal/storage/ent/fitnessstate"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

const historyPageSize = 25

// OwnerPage visits tracked histories, including owners with no remaining activities.
func (repository *Repository) OwnerPage(ctx context.Context, after uuid.UUID) ([]uuid.UUID, error) {
	return repository.client.FitnessState.Query().Where(staterow.IDGT(after)).
		Order(ent.Asc(staterow.FieldID)).Limit(historyPageSize).IDs(ctx)
}

// PendingPage repairs eligible missing facts from saved summaries, without reading originals.
func (repository *Repository) PendingPage(ctx context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
	sports := []activity.Sport{}

	for _, sport := range activity.Sports() {
		if sport.IsCycling() {
			sports = append(sports, sport)
		}
	}

	rows, err := repository.client.Activity.Query().Where(
		activityrow.UserPidEQ(owner), activityrow.IDGT(after), activityrow.DeletedAtIsNil(),
		activityrow.Or(activityrow.SportIn(sports...),
			activityrow.And(activityrow.SportEQ(activity.SportMultisport), hasCyclingSession)),
		activityrow.StartedAtNotNil(), withoutCurrentLoad,
		activityrow.HasRecordingWith(recordingrow.Or(
			recordingrow.And(recordingrow.MovingSecondsGT(0), recordingrow.MovingSecondsLT(math.Inf(1))),
			recordingrow.And(recordingrow.TimerSecondsGT(0), recordingrow.TimerSecondsLT(math.Inf(1))),
			recordingrow.And(recordingrow.ElapsedSecondsGT(0), recordingrow.ElapsedSecondsLT(math.Inf(1))),
		)),
	).Order(ent.Asc(activityrow.FieldID)).Limit(historyPageSize).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Reference, 0, len(rows))

	for _, row := range rows {
		result = append(result, activity.Reference{
			UserID: owner, ID: row.ID, RecordingID: row.RecordingID, SHA256: row.RecordingSha256,
		})
	}

	return result, nil
}

// withoutCurrentLoad expresses the correlated anti-join unsupported by a simple field filter.
func withoutCurrentLoad(selector *sql.Selector) {
	loads := sql.Table(loadrow.Table)
	current := sql.Select(loads.C(loadrow.FieldID)).From(loads).Where(sql.And(
		sql.ColumnsEQ(loads.C(loadrow.FieldID), selector.C(activityrow.FieldID)),
		sql.ColumnsEQ(loads.C(loadrow.FieldRecordingID), selector.C(activityrow.FieldRecordingID)),
		sql.ColumnsEQ(loads.C(loadrow.FieldRecordingSha256), selector.C(activityrow.FieldRecordingSha256)),
	))
	selector.Where(sql.Not(sql.Exists(current)))
}

func hasCyclingSession(selector *sql.Selector) {
	sessions := sql.Table("recording_sessions")
	sports := []any{}

	for _, sport := range activity.Sports() {
		if sport.IsCycling() {
			sports = append(sports, sport)
		}
	}

	selected := sql.Select(sessions.C("recording_id")).From(sessions).Where(sql.And(
		sql.ColumnsEQ(sessions.C("recording_id"), selector.C(activityrow.FieldRecordingID)),
		sql.In(sessions.C("sport"), sports...),
	))
	selector.Where(sql.Exists(selected))
}
