package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

const currentEfforts = `SELECT e.id FROM segment_efforts e JOIN activities a
 ON a.recording_id=e.recording_id AND a.id=$1 AND a.user_pid=$2
 AND a.recording_sha256=$3 AND a.deleted_at IS NULL
 WHERE e.recording_id=$4 AND e.segment_id=$5`

// CreateEffortViews saves typed points atomically, with endpoints and real recorded timing.
func (repository *Repository) CreateEffortViews(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	for _, query := range []string{
		`DELETE FROM segment_effort_views WHERE effort_id IN (` + currentEfforts + `)`,
		`INSERT INTO segment_effort_views(effort_id) ` + currentEfforts,
		effortPointsSQL,
	} {
		if _, err := tx.ExecContext(ctx, query, reference.ID, reference.UserID, reference.SHA256,
			reference.RecordingID, id); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}

	return tx.Commit()
}

// Flat source counters use the cumulative curve, never a constant-speed assumption.
const effortPointsSQL = `INSERT INTO segment_effort_points(effort_id,point_no,progress,elapsed_seconds,
 latitude,longitude,elevation_m,heart_rate_bpm,power_w,speed_mps)
 SELECT e.id,row_number() OVER(PARTITION BY e.id ORDER BY p.sample_no)-1,
 LEAST(1,GREATEST(0,p.progress)),p.elapsed,ST_Y(p.position),ST_X(p.position),
 p.elevation_m,p.heart_rate_bpm,p.power_w,p.speed_mps
 FROM segment_efforts e JOIN segment_effort_views v ON v.effort_id=e.id
 JOIN activities a ON a.recording_id=e.recording_id AND a.id=$1 AND a.user_pid=$2
 AND a.recording_sha256=$3 AND a.deleted_at IS NULL
 CROSS JOIN LATERAL (
  WITH observations AS (
   SELECT s.sample_no,s.progress_m,s.recorded_at,s.position,s.elevation_m,
   s.heart_rate_bpm,s.power_w,s.speed_mps,sum(COALESCE(ST_DistanceSphere(s.position,previous.position),0))
   OVER(ORDER BY s.sample_no) curve_m FROM activity_samples s
   LEFT JOIN activity_samples previous ON previous.recording_id=s.recording_id
   AND previous.sample_no=s.gps_previous_sample AND previous.sample_no>=e.first_sample
   WHERE s.recording_id=e.recording_id AND s.sample_no BETWEEN e.first_sample AND e.last_sample
   AND s.gps_accepted AND s.position IS NOT NULL AND s.recorded_at IS NOT NULL
  ), normalized AS (
   SELECT s.sample_no,s.position,s.elevation_m,s.heart_rate_bpm,s.power_w,s.speed_mps,
   COALESCE((s.progress_m-first.progress_m)/NULLIF(last.progress_m-first.progress_m,0),
   s.curve_m/NULLIF(max(s.curve_m) OVER(),0),0) progress,
   extract(epoch FROM s.recorded_at-first.recorded_at)::float8 elapsed
   FROM observations s JOIN activity_samples first ON first.recording_id=e.recording_id
   AND first.sample_no=e.first_sample JOIN activity_samples last ON last.recording_id=e.recording_id
   AND last.sample_no=e.last_sample WHERE first.recorded_at IS NOT NULL
  ) SELECT s.sample_no,s.position,s.elevation_m,s.heart_rate_bpm,s.power_w,s.speed_mps,s.progress,s.elapsed
  FROM normalized s WHERE s.sample_no IN(e.first_sample,e.last_sample)
  OR (s.sample_no-e.first_sample)%GREATEST(1,CEIL((e.last_sample-e.first_sample)::numeric/1998)::int)=0
  ORDER BY s.sample_no LIMIT 2000
 ) p WHERE e.recording_id=$4 AND e.segment_id=$5`
