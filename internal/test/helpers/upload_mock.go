package helpers

import (
	"context"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type UploadServiceMock struct {
	mock.Mock

	tb testing.TB
}

func NewUploadServiceMock(tb testing.TB) *UploadServiceMock {
	tb.Helper()

	service := &UploadServiceMock{tb: tb}
	service.Test(tb)
	tb.Cleanup(func() { service.AssertExpectations(tb) })

	return service
}

func (service *UploadServiceMock) Handler(ownerID uuid.UUID) http.Handler {
	return mockResult[http.Handler](service.tb, service.Called(ownerID))
}

func (service *UploadServiceMock) Submit(ctx context.Context, command importer.Command) (importer.Command, error) {
	values := service.Called(ctx, command)

	return mockResult[importer.Command](service.tb, values), values.Error(1)
}

func (service *UploadServiceMock) Status(ctx context.Context, command importer.Command) (importer.Result, error) {
	values := service.Called(ctx, command)

	return mockResult[importer.Result](service.tb, values), values.Error(1)
}

func (service *UploadServiceMock) List(
	ctx context.Context, ownerID uuid.UUID, query importer.ActivityQuery,
) (pagination.CursorPage[importer.Activity], error) {
	values := service.Called(ctx, ownerID, query)

	return mockResult[pagination.CursorPage[importer.Activity]](service.tb, values), values.Error(1)
}
