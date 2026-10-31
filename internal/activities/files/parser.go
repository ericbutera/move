package files

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activities"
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

func (parser *Parser) ExtractMetadata(
	ctx context.Context, activityFile activities.ActivityFile,
) (activities.Metadata, error) {
	if activityFile.Size <= 0 || activityFile.Size > MaxActivitySize {
		return activities.Metadata{}, activities.ErrInvalidActivityFile
	}

	file, err := parser.bucket.NewReader(ctx, activityFile.Key(), nil)
	if err != nil {
		return activities.Metadata{}, err
	}
	defer file.Close()

	digest := sha256.New()

	parsed, err := readActivity(ctx, io.TeeReader(io.LimitReader(file, MaxActivitySize+1), digest))
	if err != nil {
		return activities.Metadata{}, err
	}

	if file.Size() != activityFile.Size || hex.EncodeToString(digest.Sum(nil)) != activityFile.SHA256 {
		return activities.Metadata{}, activities.ErrInvalidActivityFile
	}

	return parsed.metadata(parser.locator)
}

// ActivityDate inspects the recorded date before the immutable original receives its first key.
func ActivityDate(ctx context.Context, data []byte) (time.Time, error) {
	parsed, err := readActivity(ctx, bytes.NewReader(data))
	if err != nil {
		return time.Time{}, err
	}

	metadata := parsed.metadataValue
	if metadata.Start.IsZero() || metadata.End.Before(metadata.Start) {
		return time.Time{}, activities.ErrInvalidActivityFile
	}

	return metadata.Start.UTC(), nil
}

func readActivity(ctx context.Context, input io.Reader) (extracted, error) {
	reader := bufio.NewReader(input)

	prefix, err := reader.Peek(12)
	if err != nil {
		return extracted{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	parsed := extracted{}
	if string(prefix[8:12]) == ".FIT" {
		err = parsed.parseFIT(ctx, reader)
	} else {
		err = parsed.parseXML(ctx, reader)
	}

	if err != nil {
		return extracted{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	_, err = io.Copy(io.Discard, reader)

	return parsed, err
}

type extracted struct {
	metadataValue       activities.Metadata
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

	if parsed.metadataValue.Start.IsZero() || value.Before(parsed.metadataValue.Start) {
		parsed.metadataValue.Start = value
	}

	if parsed.metadataValue.End.IsZero() || value.After(parsed.metadataValue.End) {
		parsed.metadataValue.End = value
	}
}

func (parsed *extracted) metadata(locator Locator) (activities.Metadata, error) {
	metadata := parsed.metadataValue
	if metadata.Start.IsZero() || metadata.End.Before(metadata.Start) {
		return metadata, activities.ErrInvalidActivityFile
	}

	if parsed.hasPoint {
		metadata.Location = locator.Locate(parsed.latitude, parsed.longitude)
	}

	if metadata.Type == "" {
		metadata.Type = "unknown"
	}

	metadata.Start, metadata.End = metadata.Start.UTC(), metadata.End.UTC()

	metadata.Title = strings.TrimSpace(metadata.Title)
	if metadata.Title == "" {
		metadata.Title = fmt.Sprintf("%s — %s", metadata.Type, metadata.Start.Format(time.RFC3339))
	}

	if len(metadata.Title) > 1000 {
		metadata.Title = string([]rune(metadata.Title)[:250])
	}

	return metadata, nil
}
