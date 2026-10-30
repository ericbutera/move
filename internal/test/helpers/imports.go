package helpers

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func RetainedRecording(tb testing.TB, directory string, fixture fixtures.RecordingFixture) importer.Source {
	tb.Helper()
	require.NoError(tb, os.WriteFile(filepath.Join(directory, fixture.Source.ID.String()), fixture.Data, 0o600))

	return fixture.Source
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

func (repository *ImportRepositoryMock) Retain(ctx context.Context, source importer.Source) error {
	return repository.Called(ctx, source).Error(0)
}

func (repository *ImportRepositoryMock) Source(ctx context.Context, ownerID, id uuid.UUID) (importer.Source, error) {
	values := repository.Called(ctx, ownerID, id)

	return mockResult[importer.Source](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) Result(ctx context.Context, command importer.Command) (importer.Result, error) {
	values := repository.Called(ctx, command)

	return mockResult[importer.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) Publish(
	ctx context.Context, command importer.Command, metadata importer.Metadata,
) (importer.Result, error) {
	values := repository.Called(ctx, command, metadata)

	return mockResult[importer.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) List(
	ctx context.Context, ownerID uuid.UUID, query importer.ActivityQuery,
) ([]importer.Activity, error) {
	values := repository.Called(ctx, ownerID, query)

	return mockResult[[]importer.Activity](repository.tb, values), values.Error(1)
}

type ImportSubmitterMock struct{ mock.Mock }

func NewImportSubmitterMock(tb testing.TB) *ImportSubmitterMock {
	tb.Helper()

	submitter := &ImportSubmitterMock{}
	submitter.Test(tb)
	tb.Cleanup(func() { submitter.AssertExpectations(tb) })

	return submitter
}

func (submitter *ImportSubmitterMock) Start(ctx context.Context, command importer.Command) error {
	return submitter.Called(ctx, command).Error(0)
}

func (submitter *ImportSubmitterMock) Status(ctx context.Context, command importer.Command) (string, error) {
	values := submitter.Called(ctx, command)

	return values.String(0), values.Error(1)
}
