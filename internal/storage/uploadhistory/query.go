package uploadhistory

import (
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func historyQuery(owner uuid.UUID, request models.UploadListRequest) *sql.Selector {
	query := sql.Dialect(dialect.Postgres).
		Select("id", "filename", "size_bytes", "created_at", "status", "message", "activity_id").
		From(sql.Table("activity_uploads")).Where(sql.EQ("user_pid", owner)).
		OrderBy(sql.Desc("created_at"), sql.Desc("id")).Limit(request.FetchLimit())
	if position := request.After(); position != nil {
		query.Where(sql.CompositeLT([]string{"created_at", "id"}, position.CreatedAt, position.ID))
	}

	return query
}
