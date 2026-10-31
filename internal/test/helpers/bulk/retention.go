package bulk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	bulkworker "github.com/ericbutera/move/workers/bulk"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
)

type itemRepository struct{ mock.Mock }

func (repository *itemRepository) Item(ctx context.Context, key bulk.Key) (bulk.Item, error) {
	values := repository.Called(ctx, key)

	return argument[bulk.Item](values, 0), values.Error(1)
}

func (repository *itemRepository) Job(ctx context.Context, key bulk.Key) (bulk.Job, error) {
	values := repository.Called(ctx, key)

	return argument[bulk.Job](values, 0), values.Error(1)
}

func (repository *itemRepository) ReserveSource(ctx context.Context, item bulk.Item, size int64) error {
	return repository.Called(ctx, item, size).Error(0)
}

type RetentionScenario struct {
	fixtures.BulkFixture

	Retention *bulkworker.Retention
}

func NewRetention(tb testing.TB, provider bulk.Provider) *RetentionScenario {
	tb.Helper()

	fixture := fixtures.New(fixtures.DefaultSeed).Bulk(provider)

	var data []byte
	if provider == bulk.Garmin {
		data = lo.Must(fixtures.GarminExport(1))
		fixture.Item.Entry.Inner = 0
		fixture.Item.Entry.Name = "ride-0.gpx"
	} else {
		data = lo.Must(fixtures.StravaExport([]fixtures.ArchiveFile{{
			Name: fixture.Item.Entry.Name, Data: []byte(fixtures.GPXRecording),
		}}))
	}

	archiveDirectory, activityDirectory := tb.TempDir(), tb.TempDir()
	lo.Must0(os.WriteFile(filepath.Join(archiveDirectory, fixture.Job.ID.String()), data, 0o600))

	items := new(itemRepository)
	items.Test(tb)
	tb.Cleanup(func() { items.AssertExpectations(tb) })
	items.On("Item", mock.Anything, fixture.Item.Key).Return(fixture.Item, nil).Once()
	items.On("Job", mock.Anything, fixture.Job.Key).Return(fixture.Job, nil).Once()
	items.On("ReserveSource", mock.Anything, fixture.Item, int64(len(fixtures.GPXRecording))).Return(nil).Once()

	sources := helpers.NewImportRepositoryMock(tb)
	sources.On("Source", mock.Anything, fixture.Item.OwnerID, fixture.Item.ID).
		Return(activityimport.Source{}, importer.ErrNotFound).Once()

	digest := sha256.Sum256([]byte(fixtures.GPXRecording))
	expected := activityimport.Source{
		ID: fixture.Item.ID, OwnerID: fixture.Item.OwnerID, Filename: path.Base(fixture.Item.Entry.Name),
		SHA256: hex.EncodeToString(digest[:]), Size: int64(len(fixtures.GPXRecording)),
	}
	sources.On("Retain", mock.Anything, expected).Return(nil).Once()

	return &RetentionScenario{
		BulkFixture: fixture, Retention: bulkworker.NewRetention(archiveDirectory, activityDirectory, sources, items),
	}
}
