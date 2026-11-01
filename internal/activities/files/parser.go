package files

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activities"
	stravafiles "github.com/ericbutera/move/internal/integrations/strava/files"
	"gocloud.dev/blob"
)

const MaxActivitySize int64 = 128 << 20

type Parser struct {
	bucket  *blob.Bucket
	locator Locator
}

func NewParser(bucket *blob.Bucket, locator Locator) *Parser {
	return &Parser{bucket: bucket, locator: locator}
}

func (parser *Parser) ParseActivityFile(
	ctx context.Context, activityFile activities.ActivityFile,
) (activities.ParsedActivity, error) {
	if activityFile.Size <= 0 || activityFile.Size > MaxActivitySize {
		return activities.ParsedActivity{}, activities.ErrInvalidActivityFile
	}

	file, err := parser.bucket.NewReader(ctx, activityFile.ObjectKey, nil)
	if err != nil {
		return activities.ParsedActivity{}, err
	}
	defer file.Close()

	digest := sha256.New()

	parsed, err := readActivity(ctx, io.TeeReader(io.LimitReader(file, MaxActivitySize+1), digest), activityFile.Filename)
	if err != nil {
		return activities.ParsedActivity{}, err
	}

	if file.Size() != activityFile.Size || hex.EncodeToString(digest.Sum(nil)) != activityFile.SHA256 {
		return activities.ParsedActivity{}, activities.ErrInvalidActivityFile
	}

	return parsed.activity(parser.locator)
}

func readActivity(ctx context.Context, input io.Reader, filename string) (extracted, error) {
	reader := bufio.NewReader(input)

	prefix, err := reader.Peek(12)
	if err != nil && !errors.Is(err, io.EOF) {
		return extracted{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	parsed := extracted{}

	// The format parser validates the complete content; a filename or prefix only selects it.
	switch {
	case strings.EqualFold(filepath.Ext(filename), ".json"):
		parsed.activityValue, err = stravafiles.ParseActivityFile(reader, parsed.point)
	case len(prefix) >= 12 && string(prefix[8:12]) == ".FIT":
		err = parsed.parseFIT(ctx, reader)
	default:
		err = parsed.parseXML(ctx, reader)
	}

	if err != nil {
		return extracted{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	_, err = io.Copy(io.Discard, reader)

	return parsed, err
}

type extracted struct {
	activityValue       activities.ParsedActivity
	latitude, longitude float64
	hasPoint            bool
	activities          int
	lapStart            time.Time
}

func (parsed *extracted) point(lat, lon float64) {
	if !parsed.hasPoint && validPoint(lat, lon) {
		parsed.latitude, parsed.longitude, parsed.hasPoint = lat, lon, true
	}
}

func (parsed *extracted) timestamp(value time.Time) {
	if value.IsZero() {
		return
	}

	if parsed.activityValue.Start.IsZero() || value.Before(parsed.activityValue.Start) {
		parsed.activityValue.Start = value
	}

	if parsed.activityValue.End.IsZero() || value.After(parsed.activityValue.End) {
		parsed.activityValue.End = value
	}
}

func (parsed *extracted) activity(locator Locator) (activities.ParsedActivity, error) {
	parsedActivity := parsed.activityValue
	if parsedActivity.Start.IsZero() || parsedActivity.End.Before(parsedActivity.Start) {
		return parsedActivity, activities.ErrInvalidActivityFile
	}

	if parsed.hasPoint {
		parsedActivity.Location = locator.Locate(parsed.latitude, parsed.longitude)
	}

	if parsedActivity.Type == "" {
		parsedActivity.Type = "unknown"
	}

	parsedActivity.Start, parsedActivity.End = parsedActivity.Start.UTC(), parsedActivity.End.UTC()

	parsedActivity.Title = strings.TrimSpace(parsedActivity.Title)
	if parsedActivity.Title == "" {
		parsedActivity.Title = fmt.Sprintf("%s — %s", parsedActivity.Type, parsedActivity.Start.Format(time.RFC3339))
	}

	if len(parsedActivity.Title) > 1000 {
		parsedActivity.Title = string([]rune(parsedActivity.Title)[:250])
	}

	return parsedActivity, nil
}
