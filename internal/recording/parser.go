package recording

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

	"github.com/ericbutera/move/internal/importer"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
)

const MaxRecordingSize int64 = 128 << 20

type Parser struct {
	directory string
	locator   Locator
}

func NewParser(directory string, locator Locator) *Parser {
	return &Parser{directory: directory, locator: locator}
}

func (parser *Parser) Extract(ctx context.Context, source importer.Source) (importer.Metadata, error) {
	if source.Size <= 0 || source.Size > MaxRecordingSize {
		return importer.Metadata{}, importer.ErrInvalidSource
	}

	file, err := os.Open(filepath.Join(parser.directory, source.ID.String()))
	if err != nil {
		return importer.Metadata{}, err
	}
	defer file.Close()

	digest := sha256.New()
	reader := bufio.NewReader(io.TeeReader(io.LimitReader(file, MaxRecordingSize+1), digest))

	prefix, err := reader.Peek(12)
	if err != nil {
		return importer.Metadata{}, errors.Join(importer.ErrInvalidSource, err)
	}

	parsed := extracted{}

	switch {
	case strings.HasSuffix(source.Filename, ".strava.json"):
		parsed.metadataValue, err = stravaarchive.ExtractMetadata(reader)
	case string(prefix[8:12]) == ".FIT":
		err = parsed.readFIT(ctx, reader)
	default:
		err = parsed.readXML(reader)
	}

	if err != nil {
		return importer.Metadata{}, errors.Join(importer.ErrInvalidSource, err)
	}

	if _, err = io.Copy(io.Discard, reader); err != nil {
		return importer.Metadata{}, err
	}

	stat, err := file.Stat()
	if err != nil {
		return importer.Metadata{}, err
	}

	if stat.Size() != source.Size || hex.EncodeToString(digest.Sum(nil)) != source.SHA256 {
		return importer.Metadata{}, importer.ErrInvalidSource
	}

	return parsed.metadata(parser.locator)
}

type extracted struct {
	metadataValue       importer.Metadata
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

func (parsed *extracted) metadata(locator Locator) (importer.Metadata, error) {
	metadata := parsed.metadataValue
	if metadata.Start.IsZero() || metadata.End.Before(metadata.Start) {
		return metadata, importer.ErrInvalidSource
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
