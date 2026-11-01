package strava

import (
	"bytes"
	"testing"

	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/internal/test/fixtures"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/proto"
)

type DeliveryServiceTest struct {
	Repository     *ReceiptRepositoryMock
	Submitter      *WorkflowSubmitterMock
	Service        *consumer.Service
	Delivery       consumer.Delivery
	Pending        consumer.Receipt
	Completed      consumer.Receipt
	Acknowledgment *stravav1.ActivityDeliveryReceipt
}

func NewDeliveryServiceTest(tb testing.TB) *DeliveryServiceTest {
	tb.Helper()

	return newDeliveryServiceTest(tb, stravafixtures.New(fixtures.DefaultSeed).Delivery())
}

func newDeliveryServiceTest(tb testing.TB, incoming consumer.Delivery) *DeliveryServiceTest {
	tb.Helper()
	repository := NewReceiptRepositoryMock(tb)
	submitter := NewWorkflowSubmitterMock(tb)
	pending := consumer.NewReceipt(incoming)
	acknowledgment := stravafixtures.Acknowledgment(incoming, pending)
	encoded := lo.Must(proto.Marshal(acknowledgment))

	completed := pending
	completed.Response = encoded

	return &DeliveryServiceTest{
		Repository: repository, Submitter: submitter,
		Service:  consumer.NewService(repository, submitter, stravafixtures.Time),
		Delivery: incoming, Pending: pending, Completed: completed, Acknowledgment: acknowledgment,
	}
}

func (setup *DeliveryServiceTest) ExpectNewReceipt() *mock.Call {
	find := setup.ExpectNoReceipt()
	create := setup.Repository.On("Create", mock.Anything, setup.Delivery).Return(setup.Pending, nil).Once()
	mock.InOrder(find, create)

	return create
}

func (setup *DeliveryServiceTest) ExpectNoReceipt() *mock.Call {
	return setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).
		Return(mo.None[consumer.Receipt](), nil).Once()
}

func (setup *DeliveryServiceTest) ExpectSavedReceipt() {
	setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Completed), nil).Once()
}

func (setup *DeliveryServiceTest) ExpectSubmission(err error) *mock.Call {
	input := workflows.ImportInput{UserID: setup.Delivery.UserID, DeliveryID: setup.Delivery.ID}

	return setup.Submitter.On("Submit", mock.Anything, setup.Pending.WorkflowID, input).
		Return(err).Once()
}

func (setup *DeliveryServiceTest) ExpectAcknowledgment() *mock.Call {
	return setup.Repository.On("Acknowledge", mock.Anything, setup.Pending.ID, setup.Completed.Response).
		Return(setup.Completed, nil).Once()
}

type DeliveryHandlerTest struct {
	Service        *DeliveryAcceptorMock
	Handler        *consumer.Handler
	Activity       *stravav1.ActivityChange
	Delivery       consumer.Delivery
	Acknowledgment *stravav1.ActivityDeliveryReceipt
}

func NewDeliveryHandlerTest(tb testing.TB) *DeliveryHandlerTest {
	tb.Helper()
	service := NewDeliveryAcceptorMock(tb)
	activity := stravafixtures.New(fixtures.DefaultSeed).ActivityChange()
	incoming := stravafixtures.New(fixtures.DefaultSeed).Delivery()
	acknowledgment := stravafixtures.Acknowledgment(incoming, consumer.NewReceipt(incoming))

	return &DeliveryHandlerTest{
		Service: service, Handler: consumer.NewHandler(service, stravafixtures.AppID),
		Activity: activity, Acknowledgment: acknowledgment,
	}
}

func (setup *DeliveryHandlerTest) ExpectAcceptance() {
	setup.Service.On("Accept", mock.Anything, mock.Anything).
		Run(func(arguments mock.Arguments) {
			setup.Delivery = mockhelpers.Result[consumer.Delivery](setup.Service.tb, arguments[1:])
		}).Return(setup.Acknowledgment, nil).Once()
}

func NewAcceptedDeliveryHandler(tb testing.TB) *DeliveryHandlerTest {
	tb.Helper()
	setup := NewDeliveryHandlerTest(tb)
	setup.ExpectAcceptance()

	return setup
}

func DecodeActivity(payload []byte) *stravav1.ActivityChange {
	_, encoded, _ := bytes.Cut(payload, []byte{0})
	decoded := new(stravav1.ActivityChange)
	lo.Must0(proto.Unmarshal(encoded, decoded))

	return decoded
}
