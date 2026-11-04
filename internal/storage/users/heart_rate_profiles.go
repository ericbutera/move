package users

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	profileRow "github.com/ericbutera/move/internal/storage/ent/heartrateprofile"
	"github.com/google/uuid"
)

func (repository *Repository) SaveHeartRateProfile(ctx context.Context, owner uuid.UUID,
	value activity.HeartRateProfile,
) error {
	if value.EffectiveAt.IsZero() || !value.EffectiveAt.Equal(value.EffectiveAt.UTC().Truncate(24*time.Hour)) {
		return activity.ErrHeartRateProfile
	}

	if err := activity.ValidateZoneCeilings(value.Ceilings); err != nil {
		return err
	}

	create := repository.client.HeartRateProfile.Create().SetUserPid(owner).SetEffectiveAt(value.EffectiveAt)
	if len(value.Ceilings) == 4 {
		return create.SetCeiling1(value.Ceilings[0]).SetCeiling2(value.Ceilings[1]).
			SetCeiling3(value.Ceilings[2]).SetCeiling4(value.Ceilings[3]).
			OnConflictColumns(profileRow.FieldUserPid, profileRow.FieldEffectiveAt).UpdateNewValues().Exec(ctx)
	}

	return create.OnConflictColumns(profileRow.FieldUserPid, profileRow.FieldEffectiveAt).
		Update(func(update *ent.HeartRateProfileUpsert) {
			update.ClearCeiling1().ClearCeiling2().ClearCeiling3().ClearCeiling4().SetUpdatedAt(time.Now())
		}).Exec(ctx)
}

func (repository *Repository) ListHeartRateProfiles(ctx context.Context, owner uuid.UUID,
	request models.HeartRateProfilesRequest,
) (models.HeartRateProfiles, error) {
	result := models.HeartRateProfiles{Items: []models.HeartRateProfile{}}
	query := repository.client.HeartRateProfile.Query().Where(profileRow.UserPidEQ(owner))

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return result, err
	}

	rows, err := query.Order(ent.Desc(profileRow.FieldEffectiveAt)).Limit(request.Limit).
		Offset((request.Page - 1) * request.Limit).All(ctx)
	if err != nil {
		return result, err
	}

	result.Total = count
	for _, row := range rows {
		result.Items = append(result.Items, models.HeartRateProfile{
			EffectiveDate: row.EffectiveAt.UTC().Format(time.DateOnly), CeilingsBPM: profileCeilings(row),
		})
	}

	return result, nil
}

// HeartRateProfileAt uses the activity start instant; future settings never apply to older activities.
func (repository *Repository) HeartRateProfileAt(ctx context.Context, owner uuid.UUID,
	startedAt *time.Time,
) (activity.HeartRateProfile, error) {
	if startedAt == nil {
		return activity.HeartRateProfile{}, nil
	}

	row, err := repository.client.HeartRateProfile.Query().Where(profileRow.UserPidEQ(owner),
		profileRow.EffectiveAtLTE(*startedAt)).Order(ent.Desc(profileRow.FieldEffectiveAt)).First(ctx)
	if ent.IsNotFound(err) {
		return activity.HeartRateProfile{}, nil
	}

	if err != nil {
		return activity.HeartRateProfile{}, err
	}

	return activity.HeartRateProfile{EffectiveAt: row.EffectiveAt, Ceilings: profileCeilings(row)}, nil
}

func profileCeilings(row *ent.HeartRateProfile) []int {
	if row.Ceiling1 == nil {
		return []int{}
	}

	return []int{*row.Ceiling1, *row.Ceiling2, *row.Ceiling3, *row.Ceiling4}
}
