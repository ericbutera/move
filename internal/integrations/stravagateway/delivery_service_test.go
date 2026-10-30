package stravagateway_test

import (
	"errors"
	"testing"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/mo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

var errRetryableDelivery = errors.New("synthetic retryable delivery failure")

func TestAcceptDeliverySavesReceiptBeforeWorkflowAndAcknowledgment(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())

	receipt, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.NoError(t, err)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}

func TestAcceptDeliveryReturnsOriginalReceiptAfterUnlink(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	first, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.NoError(t, err)

	// A completed receipt needs no new binding lookup, creation or workflow submission.
	setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Completed), nil).Once()

	later := func() time.Time { return fixtures.StravaTime().Add(time.Hour) }
	service := consumer.NewDeliveryService(setup.Repository, setup.Submitter, later)
	second, err := service.AcceptDelivery(t.Context(), setup.Delivery)
	require.NoError(t, err)
	assert.True(t, proto.Equal(first, second))
	setup.Repository.AssertNumberOfCalls(t, "Create", 1)
	setup.Submitter.AssertNumberOfCalls(t, "Submit", 1)
}

func TestAcceptDeliveryResumesUncertainSubmission(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(errRetryableDelivery))
	receipt, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.ErrorIs(t, err, errRetryableDelivery)
	assert.Nil(t, receipt)
	setup.Repository.AssertNotCalled(t, "Complete", mock.Anything, mock.Anything, mock.Anything)

	find := setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Pending), nil).Once()
	mock.InOrder(find, setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	receipt, err = setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.NoError(t, err)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
	setup.Repository.AssertNumberOfCalls(t, "Create", 1)
	setup.Submitter.AssertNumberOfCalls(t, "Submit", 2)
}

func TestAcceptDeliveryRetriesUnsavedAcknowledgment(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	complete := setup.Repository.On("Complete", mock.Anything, setup.Pending.ID, setup.Completed.Response).
		Return(consumer.Receipt{}, errRetryableDelivery).Once()
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(nil), complete)
	receipt, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.ErrorIs(t, err, errRetryableDelivery)
	assert.Nil(t, receipt)

	find := setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Pending), nil).Once()
	mock.InOrder(find, setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	receipt, err = setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.NoError(t, err)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
	setup.Submitter.AssertNumberOfCalls(t, "Submit", 2)
}

// Identity collisions and unauthorized bindings could cross tenant boundaries.
func TestAcceptDeliveryRejectsIdentityCollision(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Completed), nil).Once()
	setup.Delivery.Payload = append(setup.Delivery.Payload, 1)
	_, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.ErrorIs(t, err, consumer.ErrCollision)
	assert.Empty(t, setup.Submitter.Calls)
}

func TestAcceptDeliveryRequiresEstablishedBinding(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	find := setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.None[consumer.Receipt](), nil).Once()
	create := setup.Repository.On("Create", mock.Anything, setup.Delivery).Return(consumer.Receipt{}, consumer.ErrBinding).Once()
	mock.InOrder(find, create)

	_, err := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	require.ErrorIs(t, err, consumer.ErrBinding)
	assert.Empty(t, setup.Submitter.Calls)
}
