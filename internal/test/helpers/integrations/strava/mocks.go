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

type ReceiptRepositoryMock struct{ mock.Mock }

func NewReceiptRepositoryMock(tb testing.TB) *ReceiptRepositoryMock {
	tb.Helper()

	repository := new(ReceiptRepositoryMock)
	mockhelpers.Register(tb, &repository.Mock)

	return repository
}

func (repository *ReceiptRepositoryMock) Find(
	ctx context.Context, id uuid.UUID,
) (mo.Option[consumer.Receipt], error) {
	values := repository.Called(ctx, id)

	return mockhelpers.Argument[mo.Option[consumer.Receipt]](values, 0), values.Error(1)
}

func (repository *ReceiptRepositoryMock) Create(
	ctx context.Context, incoming consumer.Delivery,
) (consumer.Receipt, error) {
	values := repository.Called(ctx, incoming)

	return mockhelpers.Argument[consumer.Receipt](values, 0), values.Error(1)
}

func (repository *ReceiptRepositoryMock) Acknowledge(
	ctx context.Context, id uuid.UUID, response []byte,
) (consumer.Receipt, error) {
	values := repository.Called(ctx, id, response)

	return mockhelpers.Argument[consumer.Receipt](values, 0), values.Error(1)
}

func (repository *ReceiptRepositoryMock) CheckConnection(ctx context.Context, incoming consumer.Delivery) error {
	return repository.Called(ctx, incoming).Error(0)
}

type WorkflowSubmitterMock struct{ mock.Mock }

func NewWorkflowSubmitterMock(tb testing.TB) *WorkflowSubmitterMock {
	tb.Helper()

	submitter := new(WorkflowSubmitterMock)
	mockhelpers.Register(tb, &submitter.Mock)

	return submitter
}

func (submitter *WorkflowSubmitterMock) Submit(ctx context.Context, id string, input workflows.ImportInput) error {
	return submitter.Called(ctx, id, input).Error(0)
}

type DeliveryAcceptorMock struct{ mock.Mock }

func NewDeliveryAcceptorMock(tb testing.TB) *DeliveryAcceptorMock {
	tb.Helper()

	service := new(DeliveryAcceptorMock)
	mockhelpers.Register(tb, &service.Mock)

	return service
}

func (service *DeliveryAcceptorMock) Accept(
	ctx context.Context, incoming consumer.Delivery,
) (*stravav1.ActivityDeliveryReceipt, error) {
	values := service.Called(ctx, incoming)

	return mockhelpers.Argument[*stravav1.ActivityDeliveryReceipt](values, 0), values.Error(1)
}

type ActivityFilesMock struct{ mock.Mock }

func NewActivityFilesMock(tb testing.TB) *ActivityFilesMock {
	tb.Helper()

	files := new(ActivityFilesMock)
	mockhelpers.Register(tb, &files.Mock)

	return files
}

func (files *ActivityFilesMock) Open(
	ctx context.Context, userID uuid.UUID, fileInfo *stravav1.RetainedSource,
) (io.Reader, error) {
	values := files.Called(ctx, userID, fileInfo)

	return mockhelpers.Argument[io.Reader](values, 0), values.Error(1)
}

func (files *ActivityFilesMock) PutReader(
	ctx context.Context, file activities.ActivityFile, content io.Reader,
) (activities.ActivityFile, error) {
	values := files.Called(ctx, file, content)

	return mockhelpers.Argument[activities.ActivityFile](values, 0), values.Error(1)
}

type FilePreparerMock struct{ mock.Mock }

func NewFilePreparerMock(tb testing.TB) *FilePreparerMock {
	tb.Helper()

	preparation := new(FilePreparerMock)
	mockhelpers.Register(tb, &preparation.Mock)

	return preparation
}

func (preparation *FilePreparerMock) PrepareActivityFile(
	ctx context.Context, input workflows.ImportInput,
) (activities.ImportInput, error) {
	values := preparation.Called(ctx, input)

	return mockhelpers.Argument[activities.ImportInput](values, 0), values.Error(1)
}
