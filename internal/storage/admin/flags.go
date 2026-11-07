package admin

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/featureflag"
)

func flagRecord(row *ent.FeatureFlag) models.AdminFlag {
	return models.AdminFlag{Key: row.ID, Enabled: row.Enabled, UpdatedAt: row.UpdatedAt}
}

func (repository *Repository) Flags(ctx context.Context, request models.AdminFlagsRequest) (models.AdminFlagsPage, error) {
	query := repository.client.FeatureFlag.Query()

	if request.Q != "" {
		query.Where(featureflag.IDContainsFold(request.Q))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return models.AdminFlagsPage{}, err
	}

	rows, err := query.Order(ent.Asc(featureflag.FieldID)).
		Offset(request.Offset()).Limit(request.PerPage).All(ctx)
	if err != nil {
		return models.AdminFlagsPage{}, err
	}

	result := models.AdminFlagsPage{Flags: make([]models.AdminFlag, 0, len(rows)), Pagination: models.NewPagination(request.PageRequest, total)}

	for _, row := range rows {
		result.Flags = append(result.Flags, flagRecord(row))
	}

	return result, nil
}

func (repository *Repository) UpdateFlag(ctx context.Context, request models.AdminFlagRequest) (models.AdminFlag, error) {
	row, err := repository.client.FeatureFlag.UpdateOneID(request.Key).SetEnabled(request.Body.Enabled).Save(ctx)

	if ent.IsNotFound(err) {
		return models.AdminFlag{}, models.ErrAdminNotFound
	}

	if err != nil {
		return models.AdminFlag{}, err
	}

	return flagRecord(row), nil
}
