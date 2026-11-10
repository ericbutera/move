// Package reports reads selected activity summaries through Ent for reporting.
package reports

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	report "github.com/ericbutera/move/internal/reports"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Entries(ctx context.Context, owner uuid.UUID, request models.ReportRequest) ([]report.Entry, error) {
	_, group, err := request.Prepare()
	if err != nil {
		return nil, err
	}

	query := repository.client.Activity.Query().Where(activityrow.UserPidEQ(owner), activityrow.DeletedAtIsNil())

	sports := request.SelectedSports()
	if len(sports) == 0 {
		return []report.Entry{}, nil
	}

	query.Where(activityrow.SportIn(sports...))

	if !group.Start.IsZero() {
		query.Where(activityrow.StartedAtGTE(group.Start))
	}

	if !group.End.IsZero() {
		query.Where(activityrow.StartedAtLT(group.End))
	}

	rows, err := query.Order(ent.Desc(activityrow.FieldStartedAt), ent.Desc(activityrow.FieldID)).
		Limit(report.MaxActivities + 1).WithRecording(func(query *ent.RecordingQuery) {
		query.Select(recording.FieldID, recording.FieldUserPid, recording.FieldSha256, recording.FieldStage,
			recording.FieldTitle, recording.FieldDistanceM, recording.FieldAscentM, recording.FieldMovingSeconds,
			recording.FieldTimerSeconds, recording.FieldElapsedSeconds, recording.FieldAverageHeartRateBpm, recording.FieldMaxHeartRateBpm)
	}).All(ctx)
	if err != nil {
		return nil, err
	}

	if len(rows) > report.MaxActivities {
		return nil, report.ErrLimit
	}

	entries := make([]report.Entry, 0, len(rows))
	for _, row := range rows {
		value, err := savedEntry(row)
		if err != nil {
			return nil, err
		}

		entries = append(entries, value)
	}

	return entries, nil
}

func savedEntry(row *ent.Activity) (report.Entry, error) {
	recording := row.Edges.Recording
	if recording == nil || recording.UserPid != row.UserPid || recording.Sha256 != row.RecordingSha256 || recording.Stage != activity.RecordingComplete {
		return report.Entry{}, report.ErrUnavailable
	}

	title := recording.Title
	if row.EditedTitle != nil {
		title = *row.EditedTitle
	}

	return report.Entry{
		ID: row.ID, Title: title, Sport: row.Sport, StartedAt: row.StartedAt,
		Distance: recording.DistanceM, Ascent: recording.AscentM, Moving: recording.MovingSeconds, Timer: recording.TimerSeconds,
		Elapsed: recording.ElapsedSeconds, AverageHR: recording.AverageHeartRateBpm, MaxHR: recording.MaxHeartRateBpm,
	}, nil
}
