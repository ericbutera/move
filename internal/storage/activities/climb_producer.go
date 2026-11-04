package activities

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

type climbProjection struct {
	available bool
	climbs    []climbRow
}

type climbRow struct {
	activity.Climb

	routeStatus, routeReason string
	geometry                 []byte
}

// CreateClimbs reads full immutable input once, then publishes only to its current selection.
func (repository *Repository) CreateClimbs(ctx context.Context, reference activity.Reference) error {
	selected, err := repository.climbSelection(reference).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	value, decisions, err := recordings.New(repository.client).DerivedInput(ctx, reference.UserID, reference.RecordingID)
	if err != nil {
		return err
	}

	projection := climbProjection{}
	if selected.Sport.SupportsClimbs() &&
		(value.Summary.Context.Indoor == nil || !*value.Summary.Context.Indoor) &&
		(value.Summary.Context.Virtual == nil || !*value.Summary.Context.Virtual) {
		projection, err = projectClimbs(value.Samples, decisions)
		if err != nil {
			return err
		}
	}

	return repository.publishClimbs(ctx, reference, selected.Sport, projection)
}

func projectClimbs(samples []activity.Sample, decisions []recording.SampleDecision) (climbProjection, error) {
	detected, err := recording.DetectClimbs(samples, decisions)
	if err != nil {
		return climbProjection{}, err
	}

	projection := climbProjection{available: detected.Available}
	for _, climb := range detected.Climbs {
		route, err := recording.WindowRoute(samples, decisions, [2]int{climb.FirstSample, climb.LastSample})
		if err != nil {
			return climbProjection{}, err
		}

		encoded, err := encodeClimbGeometry(route)
		if err != nil {
			return climbProjection{}, err
		}

		projection.climbs = append(projection.climbs, climbRow{
			Climb: climb, geometry: encoded,
			routeStatus: route.Status, routeReason: route.UnavailableReason,
		})
	}

	return projection, nil
}

func (repository *Repository) publishClimbs(ctx context.Context, reference activity.Reference,
	sport activity.Sport, projection climbProjection,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := writeClimbs(ctx, tx.Client(), reference, sport, projection); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func writeClimbs(ctx context.Context, client *ent.Client, reference activity.Reference,
	sport activity.Sport, projection climbProjection,
) error {
	// Match the recording-before-selection lock order used by other output writers.
	if _, err := client.ExecContext(ctx, "SELECT id FROM recordings WHERE id=$1 FOR UPDATE",
		reference.RecordingID); err != nil {
		return err
	}

	selected, err := NewRepository(client).climbSelection(reference).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if selected.Sport != sport {
		return nil
	}

	if _, err := client.ExecContext(ctx, "DELETE FROM recording_climb_results WHERE recording_id=$1",
		reference.RecordingID); err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx, "INSERT INTO recording_climb_results(recording_id,available) VALUES($1,$2)",
		reference.RecordingID, projection.available); err != nil {
		return err
	}

	for _, climb := range projection.climbs {
		if err := insertClimb(ctx, client, reference.RecordingID, climb); err != nil {
			return err
		}
	}

	return nil
}

func insertClimb(ctx context.Context, client *ent.Client, recordingID uuid.UUID, climb climbRow) error {
	key := "climb:" + strconv.Itoa(climb.FirstSample) + ":" + strconv.Itoa(climb.LastSample)
	id := uuid.NewSHA1(recordingID, []byte(key))
	_, err := client.ExecContext(ctx, `INSERT INTO recording_climbs
 (id,recording_id,sequence,first_sample,last_sample,progress_part,start_distance_m,end_distance_m,
 distance_m,duration_seconds,ascent_m,gain_m,average_grade_percent,route_status,route_unavailable_reason,route)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,
 CASE WHEN $14='ready' THEN ST_GeomFromGeoJSON($16::text) END)`, id, recordingID, climb.Sequence,
		climb.FirstSample, climb.LastSample, climb.ProgressPart, climb.StartDistanceM, climb.EndDistanceM,
		climb.DistanceM, climb.DurationSeconds, climb.AscentM, climb.GainM, climb.AverageGradePercent,
		climb.routeStatus, climb.routeReason, string(climb.geometry))

	return err
}

func (repository *Repository) climbSelection(reference activity.Reference) *ent.ActivityQuery {
	return repository.ownedQuery(reference.UserID, reference.ID).Where(
		row.RecordingIDEQ(reference.RecordingID), row.RecordingSha256EQ(reference.SHA256),
		row.HasRecordingWith(recordingrow.Sha256EQ(reference.SHA256)),
	)
}

// GeoJSON is only the PostGIS wire format; overlays are stored as typed geometry.
func encodeClimbGeometry(route activity.Route) ([]byte, error) {
	coordinates := make([][][2]float64, 0, len(route.Parts))
	for _, part := range route.Parts {
		points := make([][2]float64, 0, len(part.Points))
		for _, point := range part.Points {
			points = append(points, [2]float64{point.Longitude, point.Latitude})
		}

		coordinates = append(coordinates, points)
	}

	return json.Marshal(struct {
		Type        string         `json:"type"`
		Coordinates [][][2]float64 `json:"coordinates"`
	}{Type: "MultiLineString", Coordinates: coordinates})
}
