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
	fixture.File = activities.NewActivityFile(fixture.File.UserID, fixture.File.Filename, fixture.Data)

	return &ActivityFilesTest{
		Bucket: bucket, Repository: repository, Store: store, Fixture: fixture,
		Key: path.Join(fixture.File.UserID.String(), fixture.File.SHA256[:2], fixture.File.SHA256),
	}
}

// ReuseFile makes object storage unavailable: a saved reference needs no object I/O.
func (setup *ActivityFilesTest) ReuseFile(activityFile activities.ActivityFile) {
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Once()
	setup.Store = storage.NewActivityFiles(nil, setup.Repository)
}
