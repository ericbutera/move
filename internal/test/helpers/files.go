package helpers

import (
	"path"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/mock"
	"gocloud.dev/blob"
)

type ActivityFilesTest struct {
	Bucket     *blob.Bucket
	Repository *ImportRepositoryMock
	Store      *storage.ActivityFiles
	Fixture    fixtures.ActivityFileFixture
	Key        string
}

func NewActivityFilesTest(tb testing.TB) *ActivityFilesTest {
	tb.Helper()
	bucket, repository := ObjectBucket(tb), NewImportRepositoryMock(tb)
	store := storage.NewActivityFiles(bucket, repository)
	factory := fixtures.New(fixtures.DefaultSeed)
	fixture := factory.ActivityFile([]byte(fixtures.GPXActivity))
	fixture.ActivityFile = activities.NewActivityFile(
		fixture.ActivityFile.UserID, fixture.ActivityFile.Filename, fixture.Data,
	)

	return &ActivityFilesTest{
		Bucket: bucket, Repository: repository, Store: store, Fixture: fixture,
		Key: path.Join(fixture.ActivityFile.UserID.String(), fixture.ActivityFile.SHA256[:2], fixture.ActivityFile.SHA256),
	}
}

// ReuseFile makes object storage unavailable: a saved ActivityFile needs no object I/O.
func (setup *ActivityFilesTest) ReuseFile(activityFile activities.ActivityFile) {
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).
		Return(activityFile, nil).Once()
	setup.Store = storage.NewActivityFiles(nil, setup.Repository)
}
