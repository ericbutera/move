package helpers

import (
	"context"
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type GatewayReceiptRepositoryMock struct {
	mock.Mock

	tb testing.TB
}

func NewGatewayReceiptRepositoryMock(tb testing.TB) *GatewayReceiptRepositoryMock {
	tb.Helper()
	repository := &GatewayReceiptRepositoryMock{tb: tb}
	repository.Test(tb)
	tb.Cleanup(func() { repository.AssertExpectations(tb) })

	return repository
}

func (repository *GatewayReceiptRepositoryMock) Find(
	ctx context.Context, id uuid.UUID,
) (mo.Option[consumer.Receipt], error) {
	result := repository.Called(ctx, id)

	return mockResult[mo.Option[consumer.Receipt]](repository.tb, result), result.Error(1)
}

func (repository *GatewayReceiptRepositoryMock) Create(
	ctx context.Context, delivery consumer.Delivery,
) (consumer.Receipt, error) {
	result := repository.Called(ctx, delivery)

	return mockResult[consumer.Receipt](repository.tb, result), result.Error(1)
}

func (repository *GatewayReceiptRepositoryMock) Complete(
	ctx context.Context, id uuid.UUID, response []byte,
) (consumer.Receipt, error) {
	result := repository.Called(ctx, id, response)

	return mockResult[consumer.Receipt](repository.tb, result), result.Error(1)
}

type GatewayWorkflowSubmitterMock struct{ mock.Mock }

func NewGatewayWorkflowSubmitterMock(tb testing.TB) *GatewayWorkflowSubmitterMock {
	tb.Helper()

	submitter := new(GatewayWorkflowSubmitterMock)
	submitter.Test(tb)
	tb.Cleanup(func() { submitter.AssertExpectations(tb) })

	return submitter
}

func (submitter *GatewayWorkflowSubmitterMock) Submit(
	ctx context.Context, id string, input integration.WebhookInput,
) error {
	return submitter.Called(ctx, id, input).Error(0)
}

type GatewayDeliveryAcceptorMock struct {
	mock.Mock

	tb testing.TB
}

func NewGatewayDeliveryAcceptorMock(tb testing.TB) *GatewayDeliveryAcceptorMock {
	tb.Helper()
	service := &GatewayDeliveryAcceptorMock{tb: tb}
	service.Test(tb)
	tb.Cleanup(func() { service.AssertExpectations(tb) })

	return service
}

func (service *GatewayDeliveryAcceptorMock) AcceptDelivery(
	ctx context.Context, delivery consumer.Delivery,
) (*gatewayv1.DeliveryReceipt, error) {
	result := service.Called(ctx, delivery)

	return mockResult[*gatewayv1.DeliveryReceipt](service.tb, result), result.Error(1)
}

func mockResult[T any](tb testing.TB, arguments mock.Arguments) T {
	tb.Helper()

	return captured[T](arguments, 0)
}

func captured[T any](arguments mock.Arguments, index int) T {
	value, ok := arguments.Get(index).(T)
	lo.Assert(ok, "mock argument must match its declared type")

	return value
}
