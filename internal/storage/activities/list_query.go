package activities

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

type listQuery struct {
	owner   uuid.UUID
	request models.ActivityListRequest
}

func (selection listQuery) filtered(client *ent.Client) *ent.ActivityQuery {
	query := client.Activity.Query().Where(activityrow.UserPidEQ(selection.owner), activityrow.DeletedAtIsNil())

	if sport := selection.request.Sport; sport != "" {
		query.Where(activityrow.SportEQ(activity.Sport(sport)))
	}

	if search := selection.request.Q; search != "" {
		if id, err := uuid.Parse(search); err == nil {
			query.Where(activityrow.IDEQ(id))
		} else {
			query.Where(activityrow.Or(activityrow.EditedTitleContainsFold(search),
				activityrow.And(activityrow.EditedTitleIsNil(), activityrow.HasRecordingWith(recording.TitleContainsFold(search)))))
		}
	}

	return query
}

func (selection listQuery) query(client *ent.Client) *ent.ActivitySelect {
	return selection.filtered(client).WithRecording().
		Order(activityrow.ByStartedAt(sql.OrderDesc(), sql.OrderNullsLast()), activityrow.ByID(sql.OrderDesc())).
		Offset(selection.request.Offset()).Limit(selection.request.PerPage).
		Select(activityrow.FieldID, activityrow.FieldUserPid, activityrow.FieldRecordingSha256,
			activityrow.FieldSport, activityrow.FieldStartedAt, activityrow.FieldRecordingID,
			activityrow.FieldEditedTitle, activityrow.FieldEditedLocationName, activityrow.FieldResolvedLocationName,
			activityrow.FieldResolvedLocationSource)
}

func (repository *Repository) Count(ctx context.Context, owner uuid.UUID, request models.ActivityListRequest) (int, error) {
	return (listQuery{owner: owner, request: request}).filtered(repository.client).Count(ctx)
}
