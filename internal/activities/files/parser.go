package files

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activities"
)

const MaxActivitySize int64 = 128 << 20

type Parser struct {
	directory string
	locator   Locator
}

func NewParser(directory string, locator Locator) *Parser {
	return &Parser{directory: directory, locator: locator}
}

func (parser *Parser) ExtractMetadata(
	ctx context.Context, source activities.ActivityFile,
) (activities.Metadata, error) {
	if source.Size <= 0 || source.Size > MaxActivitySize {
		return activities.Metadata{}, activities.ErrInvalidActivityFile
	}

	file, err := os.Open(filepath.Join(parser.directory, source.ID.String()))
	if err != nil {
		return activities.Metadata{}, err
	}
	defer file.Close()

	digest := sha256.New()
	reader := bufio.NewReader(io.TeeReader(io.LimitReader(file, MaxActivitySize+1), digest))

	prefix, err := reader.Peek(12)
	if err != nil {
		return activities.Metadata{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	parsed := extracted{}

	switch {
	case string(prefix[8:12]) == ".FIT":
		err = parsed.parseFIT(ctx, reader)
	default:
		err = parsed.parseXML(ctx, reader)
	}

	if err != nil {
		return activities.Metadata{}, errors.Join(activities.ErrInvalidActivityFile, err)
	}

	if _, err = io.Copy(io.Discard, reader); err != nil {
		return activities.Metadata{}, err
	}

	stat, err := file.Stat()
	if err != nil {
		return activities.Metadata{}, err
	}

	if stat.Size() != source.Size || hex.EncodeToString(digest.Sum(nil)) != source.SHA256 {
		return activities.Metadata{}, activities.ErrInvalidActivityFile
	}

	return parsed.metadata(parser.locator)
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
