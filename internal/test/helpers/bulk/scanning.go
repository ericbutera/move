package bulk

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/bulk/archive"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/archive"
	strava "github.com/ericbutera/move/internal/integrations/strava/archive"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/samber/lo"
)

var errInterrupted = errors.New("worker stopped after inventory commit")

// ScanAfterCrash models a committed batch whose successful response was lost.
func ScanAfterCrash(tb testing.TB, provider string) []string {
	tb.Helper()

	var data []byte
	if provider == "garmin" {
		data = lo.Must(fixtures.GarminExport(130))
	} else {
		data = lo.Must(fixtures.IndexedStravaExport(130))
	}

	location := filepath.Join(tb.TempDir(), "export.without-zip-extension")
	lo.Must0(os.WriteFile(location, data, 0o600))
	reader := lo.Must(archive.Open(location))

	tb.Cleanup(func() { _ = reader.Close() })

	var (
		checkpoint archive.Checkpoint
		names      []string
	)

	first := true
	save := func(batch archive.Batch) error {
		if len(batch.Entries) == 0 {
			return nil
		}

		checkpoint = batch.Next
		for _, entry := range batch.Entries {
			names = append(names, entry.Name)
		}

		if first {
			first = false

			return errInterrupted
		}

		return nil
	}

	scan := strava.Scan
	if provider == "garmin" {
		scan = garmin.Scan
	}

	writer := archive.NewBatchWriter(archive.Request{Path: location}, &reader.Reader, provider, save)
	_ = scan(tb.Context(), writer)
	resumed := archive.NewBatchWriter(archive.Request{Path: location, Resume: checkpoint}, &reader.Reader, provider, save)
	lo.Must0(scan(tb.Context(), resumed))
	_, err := resumed.Finish()
	lo.Must0(err)

	return names
}

func ArchiveReader(data []byte) *zip.Reader {
	return lo.Must(zip.NewReader(bytes.NewReader(data), int64(len(data))))
}
