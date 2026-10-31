package helpers

import (
	"path"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"gocloud.dev/blob"
)

type ActivityFilesTest struct {
	Bucket     *blob.Bucket
	Repository *ImportRepositoryMock
	Store      *storage.ActivityFiles
	Fixture    fixtures.ActivityFileFixture
	Metadata   activities.Metadata
	Key        string
}

func NewActivityFilesTest(tb testing.TB) *ActivityFilesTest {
	tb.Helper()
	bucket, repository := ObjectBucket(tb), NewImportRepositoryMock(tb)
	store := storage.NewActivityFiles(bucket, repository)
	factory := fixtures.New(fixtures.DefaultSeed)
	historical := factory.HistoricalActivity()
	fixture, metadata := factory.ActivityFile(historical.Data), historical.Expected
	fixture.File = activities.NewActivityFile(fixture.File.OwnerID, fixture.File.Filename, fixture.Data, metadata.Start)

	return &ActivityFilesTest{
		Bucket: bucket, Repository: repository, Store: store, Fixture: fixture, Metadata: metadata,
		Key: path.Join(fixture.File.OwnerID.String(), "2021", fixture.File.SHA256),
	}
}
