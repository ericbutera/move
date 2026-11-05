package activities

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
)

func readHeartRateZones(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	if err := readZoneSummary(ctx, client, result); err != nil {
		return err
	}

	if result.Status.HeartRateZones != "ready" {
		return nil
	}

	rows, err := client.QueryContext(ctx, `SELECT zone,lower_exclusive_bpm,upper_inclusive_bpm,
 duration_seconds,share_percent
 FROM heart_rate_zone_durations WHERE recording_id=$1 AND session_no=$2 ORDER BY zone LIMIT 5`, result.RecordingID, activity.WholeRecordingZones)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var zone models.ActivityHeartRateZone
		if err := rows.Scan(&zone.Zone, &zone.LowerExclusiveBPM, &zone.UpperInclusiveBPM, &zone.DurationSeconds,
			&zone.SharePercent); err != nil {
			return err
		}

		zone.Label = "Z" + strconv.Itoa(zone.Zone)
		result.HeartRateZones = append(result.HeartRateZones, zone)
	}

	return rows.Err()
}

func readZoneSummary(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	result.Status.HeartRateZones = models.SavedAnalysisStatus(false, false, result.HeartRateZonesError)

	rows, err := client.QueryContext(ctx, `SELECT effective_at,ceiling_1,ceiling_2,ceiling_3,ceiling_4,
 classified_seconds,unclassified_seconds FROM recording_heart_rate_zones WHERE recording_id=$1`, result.RecordingID)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return rows.Err()
	}

	var (
		date     *time.Time
		ceilings [4]*int
	)

	summary := &models.ActivityZoneSummary{CeilingsBPM: []int{}}
	if err := rows.Scan(&date, &ceilings[0], &ceilings[1], &ceilings[2], &ceilings[3],
		&summary.ClassifiedSeconds, &summary.UnclassifiedSeconds); err != nil {
		return err
	}

	if date != nil {
		summary.EffectiveDate = new(date.UTC().Format(time.DateOnly))
	}

	for _, ceiling := range ceilings {
		if ceiling != nil {
			summary.CeilingsBPM = append(summary.CeilingsBPM, *ceiling)
		}
	}

	result.HeartRateZoneSummary = summary

	result.Status.HeartRateZones = "unavailable"
	if summary.ClassifiedSeconds > 0 {
		result.Status.HeartRateZones = "ready"
	}

	return rows.Err()
}
