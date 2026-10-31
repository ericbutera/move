package helpers

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
)

func RetainedActivity(tb testing.TB, directory string, fixture fixtures.ActivityFileFixture) activities.Source {
	tb.Helper()
	lo.Must0(os.WriteFile(filepath.Join(directory, fixture.Source.ID.String()), fixture.Data, 0o600))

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

func (repository *ImportRepositoryMock) Retain(ctx context.Context, source activities.Source) error {
	return repository.Called(ctx, source).Error(0)
}

func (repository *ImportRepositoryMock) Source(ctx context.Context, ownerID, id uuid.UUID) (activities.Source, error) {
	values := repository.Called(ctx, ownerID, id)

	return mockhelpers.Result[activities.Source](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) Result(
	ctx context.Context, command activities.Command,
) (activities.Result, error) {
	values := repository.Called(ctx, command)

	return mockhelpers.Result[activities.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) SaveActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (activities.Result, error) {
	values := repository.Called(ctx, command, metadata)

	return mockhelpers.Result[activities.Result](repository.tb, values), values.Error(1)
}

func (repository *ImportRepositoryMock) List(
	ctx context.Context, ownerID uuid.UUID, query activities.ActivityQuery,
) ([]activities.Activity, error) {
	values := repository.Called(ctx, ownerID, query)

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

func (submitter *ImportSubmitterMock) Start(ctx context.Context, command activities.Command) error {
	return submitter.Called(ctx, command).Error(0)
}

func (submitter *ImportSubmitterMock) Status(ctx context.Context, command activities.Command) (string, error) {
	values := submitter.Called(ctx, command)

	return values.String(0), values.Error(1)
}
