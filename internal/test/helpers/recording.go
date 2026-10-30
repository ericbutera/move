package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/test/fixtures"
)

func RecordingParser(tb testing.TB, data []byte) (*recording.Parser, importer.Source) {
	tb.Helper()
	directory := tb.TempDir()
	fixture := fixtures.New(fixtures.DefaultSeed).Recording(data)
	source := RetainedRecording(tb, directory, fixture)

	return recording.NewParser(directory, recording.NewOfflineLocator()), source
}
