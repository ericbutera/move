package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"gocloud.dev/blob"
	"gocloud.dev/blob/memblob"
)

func RetainedActivityFile(
	tb testing.TB, bucket *blob.Bucket, fixture fixtures.ActivityFileFixture,
) activities.ActivityFile {
	tb.Helper()
	lo.Must0(bucket.WriteAll(tb.Context(), fixture.File.Key(), fixture.Data, &blob.WriterOptions{
		ContentType: "application/octet-stream", IfNotExist: true,
		Metadata: map[string]string{"filename": fixture.File.Filename, "sha256": fixture.File.SHA256},
	}))

	return fixture.File
}

type ImportRepositoryMock struct {
	mock.Mock

	tb testing.TB
}

func NewImportRepositoryMock(tb testing.TB) *ImportRepositoryMock {
	tb.Helper()

	repository := &ImportRepositoryMock{tb: tb}
	repository.Test(tb)
	tb.Cleanup(func() { repository.AssertExpectations(tb) })

	return repository
}

func (repository *ImportRepositoryMock) Retain(ctx context.Context, activityFile activities.ActivityFile) error {
	return repository.Called(ctx, activityFile).Error(0)
}

func (repository *ImportRepositoryMock) File(
	ctx context.Context, userID, id uuid.UUID,
) (activities.ActivityFile, error) {
	values := repository.Called(ctx, userID, id)

	return mockhelpers.Result[activities.ActivityFile](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) Result(
	ctx context.Context, userID, id uuid.UUID,
) (activities.Result, error) {
	values := repository.Called(ctx, userID, id)

	return mockhelpers.Result[activities.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) SaveActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (activities.Result, error) {
	values := repository.Called(ctx, command, metadata)

	return mockhelpers.Result[activities.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) List(
	ctx context.Context, userID uuid.UUID, query activities.ActivityQuery,
) ([]activities.Activity, error) {
	values := repository.Called(ctx, userID, query)

	return mockhelpers.Result[[]activities.Activity](repository.tb, values), values.Error(1)
}

type ImportSubmitterMock struct{ mock.Mock }

func NewImportSubmitterMock(tb testing.TB) *ImportSubmitterMock {
	tb.Helper()

	submitter := &ImportSubmitterMock{}
	submitter.Test(tb)
	tb.Cleanup(func() { submitter.AssertExpectations(tb) })

	return submitter
}

func (submitter *ImportSubmitterMock) Start(ctx context.Context, input activities.ImportInput) error {
	return submitter.Called(ctx, input).Error(0)
}

func (submitter *ImportSubmitterMock) Status(ctx context.Context, userID, id uuid.UUID) (string, error) {
	values := submitter.Called(ctx, userID, id)

	return values.String(0), values.Error(1)
}

func ObjectBucket(tb testing.TB) *blob.Bucket {
	tb.Helper()

	bucket := memblob.OpenBucket(nil)

	tb.Cleanup(func() { lo.Must0(bucket.Close()) })

	return bucket
}

func (repository *ImportRepositoryMock) CreateImport(ctx context.Context, command activities.Command) error {
	return repository.Called(ctx, command).Error(0)
}

func (repository *ImportRepositoryMock) FailImport(ctx context.Context, failure activities.ImportFailure) error {
	return repository.Called(ctx, failure).Error(0)
}

func (repository *ImportRepositoryMock) Import(
	ctx context.Context, userID, id uuid.UUID,
) (activities.ActivityImport, error) {
	values := repository.Called(ctx, userID, id)

	return mockhelpers.Result[activities.ActivityImport](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) CountImports(ctx context.Context, userID uuid.UUID) (int, error) {
	values := repository.Called(ctx, userID)

	return values.Int(0), values.Error(1)
}

func (repository *ImportRepositoryMock) ListImports(
	ctx context.Context, userID uuid.UUID, params pagination.Params,
) ([]activities.ActivityImport, error) {
	values := repository.Called(ctx, userID, params)

	return mockhelpers.Result[[]activities.ActivityImport](repository.tb, values), values.Error(1)
}
