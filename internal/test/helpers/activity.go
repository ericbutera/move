package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	activityfiles "github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/test/fixtures"
)

func ActivityParser(
	tb testing.TB, data []byte, options ...fixtures.ActivityFileOption,
) (*activityfiles.Parser, activities.ActivityFile) {
	tb.Helper()
	bucket := ObjectBucket(tb)
	fixture := fixtures.New(fixtures.DefaultSeed).ActivityFile(data, options...)
	activityFile := RetainedActivityFile(tb, bucket, fixture)

	return activityfiles.NewParser(bucket, activityfiles.NewOfflineLocator()), activityFile
}

func ActivityService(tb testing.TB) (*activities.Service, *ImportRepositoryMock) {
	tb.Helper()
	repository := NewImportRepositoryMock(tb)

	return activities.NewService(repository), repository
}
