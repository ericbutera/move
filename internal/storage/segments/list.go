package segments

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

func (repository *Repository) FindPage(ctx context.Context, owner uuid.UUID,
	request models.SegmentListRequest,
) ([]segment.SavedSegment, error) {
	query := repository.client.Segment.Query().Where(row.UserPidEQ(owner))
	if request.Search != "" {
		query.Where(row.Or(row.TitleContainsFold(request.Search), row.OriginalFilenameContainsFold(request.Search)))
	}

	if request.Mode != "" {
		query.Where(row.ModeEQ(request.Mode))
	}

	if after := request.After(); after != nil {
		query.Where(row.Or(row.CreatedAtLT(after.CreatedAt), row.And(row.CreatedAtEQ(after.CreatedAt), row.IDLT(after.ID))))
	}

	rows, err := query.Order(row.ByCreatedAt(sql.OrderDesc()), row.ByID(sql.OrderDesc())).
		Limit(request.FetchLimit()).Select(summaryFields()...).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]segment.SavedSegment, 0, len(rows))
	for _, value := range rows {
		result = append(result, summary(value))
	}

	return result, repository.statistics(ctx, owner, result)
}
