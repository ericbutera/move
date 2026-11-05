package segment

import (
	"bytes"
	"context"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/loader"
)

// Decode loads through the canonical native format adapter, then normalizes static geometry.
func Decode(ctx context.Context, filename string, data []byte) (Definition, error) {
	filename = path.Base(strings.ReplaceAll(filename, "\\", "/"))

	extension := strings.ToLower(path.Ext(filename))
	if len(data) == 0 || len(data) > MaxFileBytes || len(filename) > 255 ||
		(extension != activity.ExtensionGPX && extension != activity.ExtensionTCX) {
		return Definition{}, ErrInvalid
	}

	parse, err := loader.Samples(ctx, extension)
	if err != nil {
		return Definition{}, ErrInvalid
	}

	value, err := parse(bytes.NewReader(data), activity.Import{OriginalFilename: filename})
	if err != nil {
		return Definition{}, ErrInvalid
	}

	return definition(filename, strings.TrimPrefix(extension, "."), value)
}

func definition(filename, format string, value activity.Recording) (Definition, error) {
	geometry, err := recording.NormalizeRoute(value.Samples)
	if err != nil {
		return Definition{}, ErrInvalid
	}

	points := make([]Point, 0, len(geometry.Samples))
	for index, sample := range geometry.Samples {
		points = append(points, Point{
			Latitude: *sample.Latitude, Longitude: *sample.Longitude,
			Elevation: sample.Elevation, DistanceMeters: geometry.DistancesMeters[index],
		})
	}

	title := strings.TrimSpace(value.Summary.Title)
	if len([]rune(title)) > 255 {
		title = string([]rune(title)[:255])
	}

	elevationChange, grade := routeMetrics(points, geometry.DistanceMeters)

	return Definition{
		Title: title, Mode: "xc", Format: format, OriginalFilename: filename,
		DistanceMeters: geometry.DistanceMeters, Points: points,
		ElevationChangeM: elevationChange, AverageGradePercent: grade,
	}, nil
}
