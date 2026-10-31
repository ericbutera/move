package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/mo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/proto"
)

func TestAcceptDeliverySavesTheReceiptBeforeStartingWork(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	receipt, _ := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}

func TestCompletedDeliveryReturnsItsSavedReceiptWithoutResubmission(t *testing.T) {
	setup := helpers.NewGatewayDeliveryServiceTest(t)
	setup.Repository.On("Find", mock.Anything, setup.Delivery.ID).Return(mo.Some(setup.Completed), nil).Once()
	receipt, _ := setup.Service.AcceptDelivery(t.Context(), setup.Delivery)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}
