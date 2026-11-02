package archive

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/ericbutera/move/internal/activity"
)

func (builder *builder) strava(ctx context.Context, archive *zip.Reader) (resultErr error) {
	var catalog *zip.File

	for _, file := range archive.File {
		if path.Base(file.Name) == "activities.csv" {
			if catalog != nil {
				return invalid("multiple activity CSV files")
			}

			catalog = file
		}
	}

	if catalog == nil || catalog.UncompressedSize64 > bucketCSVLimit {
		return invalid("missing or oversized Strava activities.csv")
	}

	reader, err := catalog.Open()
	if err != nil {
		return invalid("cannot read Strava activities.csv")
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	records := csv.NewReader(io.LimitReader(reader, bucketCSVLimit+1))

	header, err := records.Read()
	if err != nil {
		return invalid("cannot read Strava CSV header")
	}

	header[0] = strings.TrimPrefix(header[0], "\ufeff")

	columns, err := stravaColumns(header)
	if err != nil {
		return err
	}

	root := path.Dir(catalog.Name)

	for {
		row, err := records.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return invalid("malformed Strava activity CSV")
		}

		if err := builder.stravaRow(ctx, root, row, columns); err != nil {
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
				return result, invalid("ambiguous Filename column")
			}

			result.filename = index
		case "Activity Name":
			result.title = index
		case "Activity Type":
			result.sport = index
		}
	}

	if result.id < 0 || result.filename < 0 || result.title < 0 || result.sport < 0 {
		return result, invalid("not a Strava account activity CSV")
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
		return builder.emit(activity.ArchiveEntry{
			Filename: row[columns.title], Error: "No original file is supplied for this activity",
		})
	}

	if path.Clean(filename) != filename || !strings.HasPrefix(filename, "activities/") {
		return invalid("activity CSV contains an unsafe original path")
	}

	file := builder.entries[path.Join(root, filename)]
	if file == nil {
		return builder.emit(activity.ArchiveEntry{
			Filename: filename, Error: "The original named by activities.csv is missing",
		})
	}

	name, extension, _ := fileFormat(filename)
	if extension == "" {
		return builder.emit(activity.ArchiveEntry{Filename: name, Error: "Unsupported original file format"})
	}

	metadata := activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: strings.TrimSpace(row[columns.id]),
		ArchiveSHA256: builder.source.SHA256, EntryPath: file.Name,
		Title: row[columns.title], SportType: row[columns.sport],
		MovingSeconds: csvNumber(row, columns.moving), DistanceMeters: csvNumber(row, columns.distance),
		ElapsedSeconds: csvNumber(row, columns.elapsed), AscentMeters: csvNumber(row, columns.ascent),
	}
	if metadata.ActivityID == "" {
		return invalid("missing Strava activity ID")
	}

	return builder.retain(ctx, file, &metadata)
}

func csvNumber(row []string, index int) *float64 {
	if index < 0 || strings.TrimSpace(row[index]) == "" {
		return nil
	}

	value, err := strconv.ParseFloat(row[index], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return nil
	}

	return &value
}
