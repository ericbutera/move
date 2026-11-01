package activities_test

import (
	"testing"

	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	stravafiles "github.com/ericbutera/move/internal/integrations/strava/files"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/proto"
)

func TestAcceptSavesTheReceiptBeforeStartingWork(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	mock.InOrder(setup.ExpectNewReceipt(), setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	receipt, _ := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}

func TestPendingActivityDeliveryChecksConnectionBeforeSubmission(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectPendingReceipt()
	mock.InOrder(setup.ExpectConnection(), setup.ExpectSubmission(nil), setup.ExpectAcknowledgment())
	receipt, _ := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}

func TestCompletedActivityDeliveryReturnsItsSavedReceiptWithoutResubmission(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectSavedReceipt()
	receipt, _ := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.True(t, proto.Equal(setup.Acknowledgment, receipt))
}

func TestUnsupportedActivityDeliveryDoesNotStartAnImport(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectNoReceipt()
	setup.Delivery.Operation = stravav1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY
	_, err := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.ErrorIs(t, err, consumer.ErrUnsupported)
}

func TestChangedActivityDeliveryCannotReplaceItsSavedAcknowledgment(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectSavedReceipt()
	setup.Delivery.Bytes = append(setup.Delivery.Bytes, 0)
	_, err := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.ErrorIs(t, err, consumer.ErrCollision)
}

func TestActivityDeliveryRejectsOversizedFilesBeforeSubmission(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectNoReceipt()
	setup.Delivery.Files.Activity.ByteLength = stravafiles.MaxActivityFileSize + 1
	_, err := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.ErrorIs(t, err, consumer.ErrInvalid)
}

func TestActivityDeliveryRequiresJSONBeforeSubmission(t *testing.T) {
	setup := helpers.NewDeliveryServiceTest(t)
	setup.ExpectNoReceipt()
	setup.Delivery.Files.Activity.MediaType = "application/zip"
	_, err := setup.Service.Accept(t.Context(), setup.Delivery)
	assert.ErrorIs(t, err, consumer.ErrInvalid)
}
