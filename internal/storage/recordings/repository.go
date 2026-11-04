// Package recordings stores native observations and their staged derived outputs.
package recordings

import (
	"context"
	stdsql "database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

// CreateSamples atomically saves native observations and an unselected header.
func (repository *Repository) CreateSamples(ctx context.Context, value activity.Recording) (string, error) {
	if value.Summary.Title == "" || value.Source.UserID == uuid.Nil {
		return "", activity.ErrInvalidRecording
	}

	reference, err := identify(value)
	if err != nil {
		return "", err
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return "", err
	}

	if err := createSamples(ctx, tx.Client(), value, reference); err != nil {
		return "", errors.Join(err, tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return reference.RecordingID.String(), nil
}

func createSamples(ctx context.Context, client *ent.Client, value activity.Recording,
	reference activity.Reference,
) error {
	err := createHeader(ctx, client, value, reference)
	if errors.Is(err, stdsql.ErrNoRows) {
		row, readErr := client.Recording.Get(ctx, reference.RecordingID)
		if readErr != nil {
			return readErr
		}

		if row.SourceSha256 != value.Source.SHA256 || row.UserPid != reference.UserID ||
			row.SourceURI != value.Source.RawActivity {
			return activity.ErrInvalidReference
		}

		return nil
	}

	if err != nil {
		return err
	}

	if err := writeSamples(ctx, client, reference.RecordingID, value); err != nil {
		return err
	}

	if err := writeLaps(ctx, client, reference.RecordingID, value.Laps); err != nil {
		return err
	}

	return writeEvents(ctx, client, reference.RecordingID, value.Events)
}

// Only oversized routes receive a separate display geometry. Full route parts and
// source samples remain authoritative for matching, measurements and heatmaps.
func writeRoute(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	const displayToleranceDegrees = 0.00005

	_, err := client.ExecContext(ctx, `WITH parts AS (
 SELECT recording_id,part_no,min(sample_no) first_sample,max(sample_no) last_sample,
 count(*) sample_count,ST_MakeLine(position ORDER BY sample_no) route
 FROM activity_samples WHERE recording_id=$1 AND position IS NOT NULL AND gps_accepted
 GROUP BY recording_id,part_no HAVING count(*)>=2
 ), sized AS (
 SELECT *,sum(sample_count) OVER() point_count,count(*) OVER() part_count FROM parts
 )
 INSERT INTO route_parts(recording_id,part_no,first_sample,last_sample,sample_count,route,display_route)
 SELECT recording_id,part_no,first_sample,last_sample,sample_count,route,
 CASE WHEN point_count>$2 AND part_count<=$3 THEN ST_SimplifyPreserveTopology(route,$4) END
 FROM sized`, id, activity.MaxRouteDisplayPoints, activity.MaxRouteDisplayParts, displayToleranceDegrees)

	return err
}

func (repository *Repository) Summary(ctx context.Context, source activity.Import,
	id string,
) (activity.Recording, activity.Reference, error) {
	recordingID, err := uuid.Parse(id)
	if err != nil {
		return activity.Recording{}, activity.Reference{}, activity.ErrInvalidReference
	}

	row, err := repository.client.Recording.Query().Where(recordingrow.IDEQ(recordingID),
		recordingrow.UserPidEQ(source.UserID),
		recordingrow.SourceEQ(source.Source), recordingrow.SourceIDEQ(source.SourceID),
		recordingrow.SourceSha256EQ(source.SHA256),

		recordingrow.SourceURIEQ(source.RawActivity), recordingrow.StageEQ(activity.RecordingComplete)).Only(ctx)

	if ent.IsNotFound(err) {
		return activity.Recording{}, activity.Reference{}, activity.ErrInvalidReference
	}

	if err != nil {
		return activity.Recording{}, activity.Reference{}, err
	}

	reference := activity.Reference{
		ID: source.ActivityID(), UserID: source.UserID,
		RecordingID: row.ID, SHA256: row.Sha256,
	}

	value := fromHeader(row)

	return value, reference, nil
}

// Read is for reprocessing/exports; serving and geocoding use specialized reads.
func (repository *Repository) Read(ctx context.Context, source activity.Import,
	id string,
) (activity.Recording, activity.Reference, error) {
	value, reference, err := repository.Summary(ctx, source, id)
	if err != nil {
		return activity.Recording{}, activity.Reference{}, err
	}

	if err := readChildren(ctx, repository.client, &value, reference.RecordingID); err != nil {
		return activity.Recording{}, activity.Reference{}, err
	}

	verified, err := identify(value)
	if err != nil {
		return activity.Recording{}, activity.Reference{}, err
	}

	if verified != reference {
		return activity.Recording{}, activity.Reference{}, activity.ErrInvalidReference
	}

	return value, reference, nil
}

type Coordinate struct{ Latitude, Longitude float64 }

func (repository *Repository) FirstCoordinate(ctx context.Context, source activity.Import,
	reference activity.Reference,
) (result Coordinate, found bool, resultErr error) {
	_, verified, err := repository.Summary(ctx, source, reference.RecordingID.String())
	if err != nil {
		return Coordinate{}, false, err
	}

	if verified != reference {
		return Coordinate{}, false, activity.ErrInvalidReference
	}

	rows, err := repository.client.QueryContext(ctx, `
SELECT ST_Y(position), ST_X(position)
 FROM activity_samples WHERE recording_id = $1 AND position IS NOT NULL AND gps_accepted ORDER
BY sample_no LIMIT 1
`,
		reference.RecordingID)
	if err != nil {
		return Coordinate{}, false, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return Coordinate{}, false, rows.Err()
	}

	err = rows.Scan(&result.Latitude, &result.Longitude)

	return result, true, err
}
