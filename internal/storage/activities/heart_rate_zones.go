package activities

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/users"
)

// CreateHeartRateZones runs Go sensor calculations against full saved observations.
func (repository *Repository) CreateHeartRateZones(ctx context.Context, reference activity.Reference) error {
	selected, err := repository.analysisSelection(reference).Exist(ctx)
	if err != nil || !selected {
		return err
	}

	value, _, err := recordings.New(repository.client).DerivedInput(ctx, reference.UserID, reference.RecordingID)
	if err != nil {
		return err
	}

	profile, err := users.NewRepository(repository.client).HeartRateProfileAt(ctx,
		reference.UserID, value.Summary.StartedAt)
	if err != nil {
		return err
	}

	distribution, err := recording.HeartRateZones(value.Samples, profile.Ceilings)
	if err != nil {
		return err
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := writeHeartRateZones(ctx, tx.Client(), reference, profile, distribution); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func writeHeartRateZones(ctx context.Context, client *ent.Client, reference activity.Reference,
	profile activity.HeartRateProfile, distribution recording.ZoneDistribution,
) error {
	if _, err := client.ExecContext(ctx, "SELECT id FROM recordings WHERE id=$1 FOR UPDATE",
		reference.RecordingID); err != nil {
		return err
	}

	_, err := NewRepository(client).analysisSelection(reference).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx, "DELETE FROM recording_heart_rate_zones WHERE recording_id=$1",
		reference.RecordingID); err != nil {
		return err
	}

	var date *time.Time
	if !profile.EffectiveAt.IsZero() {
		date = &profile.EffectiveAt
	}

	var ceilings [4]*int
	for index, ceiling := range profile.Ceilings {
		ceilings[index] = new(ceiling)
	}

	_, err = client.ExecContext(ctx, `INSERT INTO recording_heart_rate_zones
 (recording_id,effective_at,ceiling_1,ceiling_2,ceiling_3,ceiling_4,classified_seconds,unclassified_seconds)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, reference.RecordingID, date, ceilings[0], ceilings[1], ceilings[2], ceilings[3],
		distribution.ClassifiedSeconds, distribution.UnclassifiedSeconds)
	if err != nil {
		return err
	}

	for _, zone := range distribution.Zones {
		if _, err := client.ExecContext(ctx, `INSERT INTO heart_rate_zone_durations
 (recording_id,zone,lower_exclusive_bpm,upper_inclusive_bpm,duration_seconds,share_percent)
 VALUES($1,$2,$3,$4,$5,$6)`, reference.RecordingID, zone.Zone, zone.LowerExclusiveBPM, zone.UpperInclusiveBPM,
			zone.DurationSeconds, zone.SharePercent); err != nil {
			return err
		}
	}

	return nil
}
