package activities

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	"github.com/google/uuid"
)

type cursor struct {
	StartedAt *time.Time     `json:"started_at"`
	ID        uuid.UUID      `json:"id"`
	Sport     activity.Sport `json:"sport,omitempty"`
}

func after(value string, sport activity.Sport) (predicate.Activity, error) {
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(data) > 256 {
		return nil, activity.ErrInvalidCursor
	}

	var position cursor
	if err := json.Unmarshal(data, &position); err != nil || position.ID == uuid.Nil {
		return nil, activity.ErrInvalidCursor
	}

	if position.Sport != sport {
		return nil, activity.ErrInvalidCursor
	}

	if position.StartedAt == nil {
		return activityrow.And(activityrow.StartedAtIsNil(), activityrow.IDLT(position.ID)), nil
	}

	return activityrow.Or(activityrow.StartedAtLT(*position.StartedAt), activityrow.StartedAtIsNil(),
		activityrow.And(activityrow.StartedAtEQ(*position.StartedAt), activityrow.IDLT(position.ID))), nil
}

// List uses recorded start and ID keyset pagination; untimed activities follow timed ones.
func (repository *Repository) List(ctx context.Context,
	owner uuid.UUID,
	request activity.PageRequest) (activity.Page,
	error,
) {
	query := repository.client.Activity.Query().Where(activityrow.UserPidEQ(owner)).WithRecording()

	if request.Sport != "" {
		query = query.Where(activityrow.SportEQ(request.Sport))
	}

	if request.Cursor != "" {
		predicate, err := after(request.Cursor, request.Sport)
		if err != nil {
			return activity.Page{}, err
		}

		query = query.Where(predicate)
	}

	limit := request.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}

	rows,
		err := query.Order(activityrow.ByStartedAt(sql.OrderDesc(),
		sql.OrderNullsLast()),
		activityrow.ByID(sql.OrderDesc())).
		Limit(limit+1).Select(activityrow.FieldID, activityrow.FieldSport, activityrow.FieldStartedAt,
		activityrow.FieldRecordingID,
		activityrow.FieldEditedTitle, activityrow.FieldEditedLocationName, activityrow.FieldResolvedLocationName,
		activityrow.FieldResolvedLocationSource).All(ctx)
	if err != nil {
		return activity.Page{}, err
	}

	result, err := page(rows, limit, request.Sport)
	if err != nil {
		return result, err
	}

	err = repository.addRouteAvailability(ctx, &result)

	return result, err
}

func page(rows []*ent.Activity, limit int, sport activity.Sport) (activity.Page, error) {
	result := activity.Page{Activities: []activity.Saved{}}

	if len(rows) > limit {
		last := rows[limit-1]

		data, err := json.Marshal(cursor{StartedAt: last.StartedAt, ID: last.ID, Sport: sport})
		if err != nil {
			return activity.Page{}, err
		}

		next := base64.RawURLEncoding.EncodeToString(data)
		result.NextCursor = &next
		rows = rows[:limit]
	}

	for _, row := range rows {
		result.Activities = append(result.Activities, saved(row))
	}

	return result, nil
}
