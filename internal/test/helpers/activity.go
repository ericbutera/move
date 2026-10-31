package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	activityfiles "github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/test/fixtures"
)

func ActivityParser(tb testing.TB, data []byte) (*activityfiles.Parser, activities.Source) {
	tb.Helper()
	directory := tb.TempDir()
	fixture := fixtures.New(fixtures.DefaultSeed).ActivityFile(data)
	source := RetainedActivity(tb, directory, fixture)

	return activityfiles.NewParser(directory, activityfiles.NewOfflineLocator()), source
}

func ActivityService(tb testing.TB) (*activities.Service, *ImportRepositoryMock) {
	tb.Helper()
	repository := NewImportRepositoryMock(tb)

	return activities.NewService(repository), repository
}
