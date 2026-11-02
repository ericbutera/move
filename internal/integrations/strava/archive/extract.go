// Package archive owns strava account-export layout and metadata rules.
package archive

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	shared "github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/recording"
)

type builder struct{ *shared.Extraction }

func Extract(ctx context.Context, extraction *shared.Extraction, archive *zip.Reader) (resultErr error) {
	builder := builder{Extraction: extraction}

	checkpoint := builder.Checkpoint()
	if checkpoint.Part == 0 && checkpoint.Total != checkpoint.Offset {
		return shared.Invalid("Strava checkpoint row count does not match its offset")
	}

	if builder.Checkpoint().Part > 1 {
		return shared.Invalid("invalid Strava checkpoint part")
	}

	if builder.Checkpoint().Part == 1 {
		return nil
	}

	catalog, err := activityCSV(archive)
	if err != nil {
		return err
	}

	reader, err := catalog.Open()
	if err != nil {
		return shared.Invalid("cannot read Strava activities.csv")
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	records := csv.NewReader(io.LimitReader(reader, bucketCSVLimit+1))

	header, err := records.Read()
	if err != nil {
		return shared.Invalid("cannot read Strava CSV header")
	}

	header[0] = strings.TrimPrefix(header[0], "\ufeff")

	columns, err := stravaColumns(header)
	if err != nil {
		return err
	}

	return builder.stravaRows(ctx, records, path.Dir(catalog.Name), columns)
}

func activityCSV(archive *zip.Reader) (*zip.File, error) {
	var catalog *zip.File

	for _, file := range archive.File {
		if path.Base(file.Name) == "activities.csv" {
			if catalog != nil {
				return nil, shared.Invalid("multiple activity CSV files")
			}

			catalog = file
		}
	}

	if catalog == nil || catalog.UncompressedSize64 > bucketCSVLimit {
		return nil, shared.Invalid("missing or oversized Strava activities.csv")
	}

	return catalog, nil
}

func (builder *builder) stravaRows(ctx context.Context, records *csv.Reader, root string, columns columns) error {
	rowIndex := 0

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		row, err := records.Read()
		if errors.Is(err, io.EOF) {
			if rowIndex < builder.Checkpoint().Offset {
				return shared.Invalid("checkpoint exceeds Strava CSV")
			}

			return builder.Advance(ctx, 1, 0)
		}

		if err != nil {
			return shared.Invalid("malformed Strava activity CSV")
		}

		rowIndex++
		if rowIndex <= builder.Checkpoint().Offset {
			continue
		}

		if err := builder.stravaRow(ctx, root, row, columns); err != nil {
			return err
		}

		if err := builder.Advance(ctx, 0, rowIndex); err != nil {
			return err
		}
	}
}

const bucketCSVLimit = 16 * 1024 * 1024

type columns struct{ id, filename, title, sport, moving, distance, elapsed, ascent int }

func stravaColumns(header []string) (columns, error) {
	result := columns{id: -1, filename: -1, title: -1, sport: -1, moving: -1, distance: -1, elapsed: -1, ascent: -1}

	for index, name := range header {
		switch name {
		case "Activity ID":
			result.id = index
		case "Filename":
			if result.filename >= 0 {
				return result, shared.Invalid("ambiguous Filename column")
			}

			result.filename = index
		case "Activity Name":
			result.title = index
		case "Activity Type":
			result.sport = index
		}
	}

	if result.id < 0 || result.filename < 0 || result.title < 0 || result.sport < 0 {
		return result, shared.Invalid("not a Strava account activity CSV")
	}

	result.metrics(header)

	return result, nil
}

func (result *columns) metrics(header []string) {
	// Strava repeats display Distance/Elapsed headers before Filename. The later
	// metric block contains SI values; never silently select a display-distance column.
	for index := result.filename + 1; index < len(header); index++ {
		switch header[index] {
		case "Moving Time":
			result.moving = index
		case "Distance":
			result.distance = index
		case "Elapsed Time":
			result.elapsed = index
		case "Elevation Gain":
			result.ascent = index
		}
	}
}

func (builder *builder) stravaRow(ctx context.Context, root string, row []string, columns columns) error {
	filename := strings.TrimSpace(row[columns.filename])
	if filename == "" {
		return builder.Emit(ctx, activity.ArchiveEntry{
			Filename: row[columns.title], Error: "No original file is supplied for this activity",
		})
	}

	if path.Clean(filename) != filename || !strings.HasPrefix(filename, "activities/") {
		return shared.Invalid("activity CSV contains an unsafe original path")
	}

	file := builder.Entry(path.Join(root, filename))
	if file == nil {
		return builder.Emit(ctx, activity.ArchiveEntry{
			Filename: filename, Error: "The original named by activities.csv is missing",
		})
	}

	name, extension, _ := shared.FileFormat(filename)
	if extension == "" {
		return builder.Emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Unsupported original file format"})
	}

	metadata := activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: strings.TrimSpace(row[columns.id]),
		ArchiveSHA256: builder.SourceSHA256(), EntryPath: file.Name,
		Title: row[columns.title], SportType: row[columns.sport],
		MovingSeconds: csvNumber(row, columns.moving), DistanceMeters: csvNumber(row, columns.distance),
		ElapsedSeconds: csvNumber(row, columns.elapsed), AscentMeters: csvNumber(row, columns.ascent),
	}
	if metadata.ActivityID == "" {
		return shared.Invalid("missing Strava activity ID")
	}

	return builder.Retain(ctx, file, &metadata)
}

func csvNumber(row []string, index int) *float64 {
	if index < 0 || strings.TrimSpace(row[index]) == "" {
		return nil
	}

	value, err := strconv.ParseFloat(row[index], 64)
	if err != nil {
		return nil
	}

	return recording.Nonnegative(&value)
}
