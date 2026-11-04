package activities

import (
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	"github.com/google/uuid"
)

// listQuery translates one prepared request into the owning repository's Ent query.
type listQuery struct {
	owner   uuid.UUID
	request models.ListRequest
}

func (selection listQuery) query(client *ent.Client) *ent.ActivitySelect {
	return client.Activity.Query().Where(selection.predicates()...).WithRecording().
		Order(activityrow.ByStartedAt(sql.OrderDesc(), sql.OrderNullsLast()), activityrow.ByID(sql.OrderDesc())).
		Limit(selection.request.FetchLimit()).
		Select(activityrow.FieldID, activityrow.FieldUserPid, activityrow.FieldRecordingSha256,
			activityrow.FieldSport, activityrow.FieldStartedAt, activityrow.FieldRecordingID,
			activityrow.FieldEditedTitle, activityrow.FieldEditedLocationName, activityrow.FieldResolvedLocationName,
			activityrow.FieldResolvedLocationSource)
}

func (selection listQuery) predicates() []predicate.Activity {
	result := []predicate.Activity{activityrow.UserPidEQ(selection.owner), activityrow.DeletedAtIsNil()}
	if sport := selection.request.Sport; sport != "" {
		result = append(result, activityrow.SportEQ(activity.Sport(sport)))
	}

	if cursor := selection.request.After(); cursor != nil {
		result = append(result, after(cursor))
	}

	return result
}

func after(position *models.ListPosition) predicate.Activity {
	if position.StartedAt == nil {
		return activityrow.And(activityrow.StartedAtIsNil(), activityrow.IDLT(position.ID))
	}

	return activityrow.Or(activityrow.StartedAtLT(*position.StartedAt), activityrow.StartedAtIsNil(),
		activityrow.And(activityrow.StartedAtEQ(*position.StartedAt), activityrow.IDLT(position.ID)))
}
