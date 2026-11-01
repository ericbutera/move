package strava

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type ReceiptRepositoryMock struct {
	mock.Mock

	tb testing.TB
}

func NewReceiptRepositoryMock(tb testing.TB) *ReceiptRepositoryMock {
	tb.Helper()
	repository := &ReceiptRepositoryMock{tb: tb}
	repository.Test(tb)
	tb.Cleanup(func() { repository.AssertExpectations(tb) })

	return repository
}

func (repository *ReceiptRepositoryMock) Find(
	ctx context.Context, id uuid.UUID,
) (mo.Option[consumer.Receipt], error) {
	result := repository.Called(ctx, id)

	return mockhelpers.Result[mo.Option[consumer.Receipt]](repository.tb, result), result.Error(1)
}

func (repository *ReceiptRepositoryMock) Create(
	ctx context.Context, incoming consumer.Delivery,
) (consumer.Receipt, error) {
	result := repository.Called(ctx, incoming)

	return mockhelpers.Result[consumer.Receipt](repository.tb, result), result.Error(1)
}

func (repository *ReceiptRepositoryMock) Acknowledge(
	ctx context.Context, id uuid.UUID, response []byte,
) (consumer.Receipt, error) {
	result := repository.Called(ctx, id, response)

	return mockhelpers.Result[consumer.Receipt](repository.tb, result), result.Error(1)
}

type WorkflowSubmitterMock struct{ mock.Mock }

func NewWorkflowSubmitterMock(tb testing.TB) *WorkflowSubmitterMock {
	tb.Helper()

	submitter := new(WorkflowSubmitterMock)
	submitter.Test(tb)
	tb.Cleanup(func() { submitter.AssertExpectations(tb) })

	return submitter
}

func (submitter *WorkflowSubmitterMock) Submit(
	ctx context.Context, id string, input workflows.ImportInput,
) error {
	return submitter.Called(ctx, id, input).Error(0)
}

type DeliveryAcceptorMock struct {
	mock.Mock

	tb testing.TB
}

func NewDeliveryAcceptorMock(tb testing.TB) *DeliveryAcceptorMock {
	tb.Helper()
	service := &DeliveryAcceptorMock{tb: tb}
	service.Test(tb)
	tb.Cleanup(func() { service.AssertExpectations(tb) })

	return service
}

func (service *DeliveryAcceptorMock) Accept(
	ctx context.Context, incoming consumer.Delivery,
) (*stravav1.ActivityDeliveryReceipt, error) {
	result := service.Called(ctx, incoming)

	return mockhelpers.Result[*stravav1.ActivityDeliveryReceipt](service.tb, result), result.Error(1)
}

func (repository *ReceiptRepositoryMock) CheckConnection(ctx context.Context, incoming consumer.Delivery) error {
	return repository.Called(ctx, incoming).Error(0)
}

type ActivityFilesMock struct {
	mock.Mock

	tb testing.TB
}

func NewActivityFilesMock(tb testing.TB) *ActivityFilesMock {
	tb.Helper()
	files := &ActivityFilesMock{tb: tb}
	files.Test(tb)
	tb.Cleanup(func() { files.AssertExpectations(tb) })

	return files
}

func (files *ActivityFilesMock) Open(
	ctx context.Context, userID uuid.UUID, fileInfo *stravav1.RetainedSource,
) (io.Reader, error) {
	result := files.Called(ctx, userID, fileInfo)

	return mockhelpers.Result[io.Reader](files.tb, result), result.Error(1)
}

func (files *ActivityFilesMock) PutReader(
	ctx context.Context, file activities.ActivityFile, content io.Reader,
) (activities.ActivityFile, error) {
	result := files.Called(ctx, file, content)

	return mockhelpers.Result[activities.ActivityFile](files.tb, result), result.Error(1)
}

type FilePreparerMock struct {
	mock.Mock

	tb testing.TB
}

func NewFilePreparerMock(tb testing.TB) *FilePreparerMock {
	tb.Helper()
	preparation := &FilePreparerMock{tb: tb}
	preparation.Test(tb)
	tb.Cleanup(func() { preparation.AssertExpectations(tb) })

	return preparation
}

func (preparation *FilePreparerMock) PrepareActivityFile(
	ctx context.Context, input workflows.ImportInput,
) (activities.ImportInput, error) {
	result := preparation.Called(ctx, input)

	return mockhelpers.Result[activities.ImportInput](preparation.tb, result), result.Error(1)
}
