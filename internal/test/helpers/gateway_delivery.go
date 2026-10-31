package helpers

import (
	"bytes"
	"testing"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/proto"
)

type GatewayDeliveryServiceTest struct {
	Repository     *GatewayReceiptRepositoryMock
	Submitter      *GatewayWorkflowSubmitterMock
	Service        *consumer.DeliveryService
	Delivery       consumer.Delivery
	Pending        consumer.Receipt
	Completed      consumer.Receipt
	Acknowledgment *gatewayv1.DeliveryReceipt
}

func NewGatewayDeliveryServiceTest(tb testing.TB) *GatewayDeliveryServiceTest {
	tb.Helper()
	repository := NewGatewayReceiptRepositoryMock(tb)
	submitter := NewGatewayWorkflowSubmitterMock(tb)
	delivery := fixtures.New(fixtures.DefaultSeed).GatewayDelivery()
	pending := consumer.NewReceipt(delivery)
	acknowledgment := fixtures.GatewayAcknowledgment(delivery, pending)
	encoded := lo.Must(proto.Marshal(acknowledgment))

	completed := pending
	completed.Response = encoded

	return &GatewayDeliveryServiceTest{
		Repository: repository, Submitter: submitter,
		Service:  consumer.NewDeliveryService(repository, submitter, fixtures.StravaTime),
		Delivery: delivery, Pending: pending, Completed: completed, Acknowledgment: acknowledgment,
	}
}

func (setup *GatewayDeliveryServiceTest) ExpectNewReceipt() *mock.Call {
	find := setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).
		Return(mo.None[consumer.Receipt](), nil).Once()
	create := setup.Repository.On("Create", mock.Anything, setup.Delivery).Return(setup.Pending, nil).Once()
	mock.InOrder(find, create)

	return create
}

func (setup *GatewayDeliveryServiceTest) ExpectSubmission(err error) *mock.Call {
	return setup.Submitter.On("Submit", mock.Anything, setup.Pending.WorkflowID, setup.Delivery.Input).
		Return(err).Once()
}

func (setup *GatewayDeliveryServiceTest) ExpectAcknowledgment() *mock.Call {
	return setup.Repository.On("Complete", mock.Anything, setup.Pending.ID, setup.Completed.Response).
		Return(setup.Completed, nil).Once()
}

type GatewayDeliveryHandlerTest struct {
	Service             *GatewayDeliveryAcceptorMock
	Handler             *consumer.DeliveryHandler
	Payload             *gatewayv1.DeliveryPayload
	Delivery            consumer.Delivery
	Acknowledgment      *gatewayv1.ActivityDeliveryReceipt
	savedAcknowledgment *gatewayv1.DeliveryReceipt
}

func NewGatewayDeliveryHandlerTest(tb testing.TB, example fixtures.GatewayCase) *GatewayDeliveryHandlerTest {
	tb.Helper()
	service := NewGatewayDeliveryAcceptorMock(tb)
	payload := fixtures.New(fixtures.DefaultSeed).GatewayPayload(example)
	delivery := fixtures.New(fixtures.DefaultSeed).GatewayDelivery()
	acknowledgment := fixtures.GatewayAcknowledgment(delivery, consumer.NewReceipt(delivery))

	return &GatewayDeliveryHandlerTest{
		Service: service, Handler: consumer.NewDeliveryHandler(service, fixtures.GatewayAppID),
		Payload:             payload,
		Acknowledgment:      fixtures.TypedGatewayReceipt(acknowledgment),
		savedAcknowledgment: acknowledgment,
	}
}

func (setup *GatewayDeliveryHandlerTest) ExpectAcceptance() {
	setup.Service.On("AcceptDelivery", mock.Anything, mock.Anything).
		Run(func(arguments mock.Arguments) {
			setup.Delivery = mockResult[consumer.Delivery](setup.Service.tb, arguments[1:])
		}).Return(setup.savedAcknowledgment, nil).Once()
}

func NewAcceptedGatewayHandler(tb testing.TB, example fixtures.GatewayCase) *GatewayDeliveryHandlerTest {
	tb.Helper()
	setup := NewGatewayDeliveryHandlerTest(tb, example)
	setup.ExpectAcceptance()

	return setup
}

func DecodeGatewayActivity(payload []byte) *gatewayv1.ActivityChange {
	_, encoded, _ := bytes.Cut(payload, []byte{0})
	decoded := new(gatewayv1.ActivityChange)
	lo.Must0(proto.Unmarshal(encoded, decoded))

	return decoded
}
