package fitness

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/users"
)

// Load publication consumes the completed zone producer; it never analyzes samples.
func savedLoadZones(ctx context.Context, client *ent.Client, reference activity.Reference, started *time.Time) (map[int][]activity.HeartRateZone, error) {
	zones, complete, err := readLoadZones(ctx, client, reference)
	if err != nil || complete {
		return zones, err
	}

	profile, err := users.NewRepository(client).HeartRateProfileAt(ctx, reference.UserID, started)
	if err != nil {
		return nil, err
	}

	if len(profile.Ceilings) > 0 {
		return nil, activity.ErrIncompleteRecording
	}

	return zones, nil
}

func readLoadZones(ctx context.Context, client *ent.Client, reference activity.Reference) (zones map[int][]activity.HeartRateZone, complete bool, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT d.session_no,d.zone,d.duration_seconds FROM recording_heart_rate_zones r
 LEFT JOIN heart_rate_zone_durations d ON d.recording_id=r.recording_id WHERE r.recording_id=$1 ORDER BY d.session_no,d.zone`, reference.RecordingID)
	if err != nil {
		return nil, false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	zones = make(map[int][]activity.HeartRateZone)

	for rows.Next() {
		var (
			session, number *int
			seconds         *float64
		)
		if err := rows.Scan(&session, &number, &seconds); err != nil {
			return nil, false, err
		}

		complete = true

		if session != nil && number != nil && seconds != nil {
			zones[*session] = append(zones[*session], activity.HeartRateZone{Zone: *number, DurationSeconds: *seconds})
		}
	}

	return zones, complete, rows.Err()
}
