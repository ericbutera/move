package admin

import (
	"context"

	domain "github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	entactivity "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

func (repository *Repository) activityQuery() *ent.ActivityQuery {
	return repository.client.Activity.Query().Where(entactivity.DeletedAtIsNil()).
		WithRecording(func(query *ent.RecordingQuery) { query.Select(recording.FieldTitle, recording.FieldKind) })
}

func activityRecord(row *ent.Activity) models.AdminActivity {
	title := row.Edges.Recording.Title

	if row.EditedTitle != nil {
		title = *row.EditedTitle
	}

	return models.AdminActivity{
		ID: row.ID, UserID: row.UserPid, Title: title, Sport: row.Sport,
		Source: row.Source, SourceID: row.SourceID, Format: row.Edges.Recording.Kind,
		RecordingID: row.RecordingID, StartedAt: row.StartedAt, CreatedAt: row.CreatedAt,
	}
}

func filterActivities(query *ent.ActivityQuery, request models.AdminActivitiesRequest) {
	if request.UserID != uuid.Nil {
		query.Where(entactivity.UserPidEQ(request.UserID))
	}

	if request.Source != "" {
		query.Where(entactivity.SourceEQ(request.Source))
	}

	if request.Sport != "" {
		query.Where(entactivity.SportEQ(domain.Sport(request.Sport)))
	}

	if request.Q == "" {
		return
	}

	if id, err := uuid.Parse(request.Q); err == nil {
		query.Where(entactivity.IDEQ(id))

		return
	}

	query.Where(entactivity.Or(entactivity.EditedTitleContainsFold(request.Q),
		entactivity.And(entactivity.EditedTitleIsNil(), entactivity.HasRecordingWith(recording.TitleContainsFold(request.Q)))))
}

func (repository *Repository) Activities(ctx context.Context, request models.AdminActivitiesRequest) (models.AdminActivitiesPage, error) {
	query := repository.activityQuery()
	filterActivities(query, request)

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return models.AdminActivitiesPage{}, err
	}

	rows, err := query.Order(ent.Desc(entactivity.FieldCreatedAt), ent.Desc(entactivity.FieldID)).
		Offset(request.Offset()).Limit(request.PerPage).All(ctx)
	if err != nil {
		return models.AdminActivitiesPage{}, err
	}

	result := models.AdminActivitiesPage{Activities: make([]models.AdminActivity, 0, len(rows)), Pagination: models.NewPagination(request.PageRequest, total)}

	for _, row := range rows {
		result.Activities = append(result.Activities, activityRecord(row))
	}

	return result, repository.activityUsers(ctx, result.Activities)
}

func (repository *Repository) activityUsers(ctx context.Context, rows []models.AdminActivity) error {
	ids := make([]uuid.UUID, 0, len(rows))

	for _, row := range rows {
		ids = append(ids, row.UserID)
	}

	users, err := repository.client.User.Query().Where(user.PidIn(ids...)).
		Select(user.FieldPid, user.FieldName).All(ctx)
	if err != nil {
		return err
	}

	names := make(map[uuid.UUID]string, len(users))

	for _, row := range users {
		names[row.Pid] = row.Name
	}

	for index := range rows {
		rows[index].UserName = names[rows[index].UserID]
	}

	return nil
}

func (repository *Repository) Activity(ctx context.Context, id uuid.UUID) (models.AdminActivity, error) {
	row, err := repository.activityQuery().Where(entactivity.IDEQ(id)).Only(ctx)

	if ent.IsNotFound(err) {
		return models.AdminActivity{}, models.ErrAdminNotFound
	}

	if err != nil {
		return models.AdminActivity{}, err
	}

	return activityRecord(row), nil
}
