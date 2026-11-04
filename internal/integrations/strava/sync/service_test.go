package stravasync_test

import (
	"context"
	"testing"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/strava/sync"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type receiptStore struct {
	saved   mo.Option[consumer.Receipt]
	events  *[]string
	creates int
}

func (store *receiptStore) Find(context.Context, uuid.UUID) (mo.Option[consumer.Receipt], error) {
	return store.saved, nil
}

func (store *receiptStore) Create(_ context.Context, message consumer.Message) (consumer.Receipt, error) {
	store.creates++
	*store.events = append(*store.events, "save")
	receipt := consumer.NewReceipt(message)
	store.saved = mo.Some(receipt)

	return receipt, nil
}

func (store *receiptStore) Acknowledge(_ context.Context, _ uuid.UUID, response []byte) (consumer.Receipt, error) {
	*store.events = append(*store.events, "ack")
	receipt := store.saved.MustGet()
	receipt.Response = response
	store.saved = mo.Some(receipt)

	return receipt, nil
}

type submitter struct {
	events  *[]string
	calls   int
	failure error
}

func (submitter *submitter) Submit(context.Context, string, workflows.ImportInput) error {
	submitter.calls++
	*submitter.events = append(*submitter.events, "start")

	return submitter.failure
}

func deletionMessage(t *testing.T) consumer.Message {
	t.Helper()

	now := timestamppb.New(time.Now())
	value := &gatewayv1.ActivityDeletion{ActivityId: 12, Context: &gatewayv1.DeliveryContext{
		DeliveryId: uuid.NewString(), EventId: uuid.NewString(),
		Binding: &gatewayv1.AppBinding{
			AppId:                "fixture",
			OwnerId:              uuid.NewString(),
			LinkId:               uuid.NewString(),
			ConnectionId:         uuid.NewString(),
			AthleteId:            1,
			ConnectionGeneration: 1,
		},

		EventTime:         now,
		ReceivedAt:        now,
		FirstDeliveryAt:   now,
		SubscriptionId:    1,
		Authority:         gatewayv1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK,
		ProviderEventJson: []byte("{}"),
	}}
	metadata := consumer.NormalizeMessage(value.GetContext())
	metadata.Operation = gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY
	metadata.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
	metadata.Event.ObjectId = 12
	metadata.Event.AspectType = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE
	message, err := consumer.ParseActivityMessage(value, metadata, "fixture")
	require.NoError(t, err)

	return message
}

func TestReceiptCommitsBeforeTemporalAndReplaysAfterUnlink(t *testing.T) {
	t.Parallel()

	events := []string{}
	store := &receiptStore{events: &events}
	submitter := &submitter{events: &events}
	service := consumer.NewService(store, submitter, time.Now)
	message := deletionMessage(t)
	first, err := service.Accept(t.Context(), message)
	require.NoError(t, err)
	second, err := service.Accept(t.Context(), message)
	require.NoError(t, err)
	require.True(t, proto.Equal(first, second))
	require.Equal(t, []string{"save", "start", "ack"}, events)
	require.Equal(t, 1, store.creates)
}

func TestChangedDeliveryCannotReplaceOriginal(t *testing.T) {
	t.Parallel()

	events := []string{}
	store := &receiptStore{events: &events}
	submitter := &submitter{events: &events}
	service := consumer.NewService(store, submitter, time.Now)
	message := deletionMessage(t)
	_, err := service.Accept(t.Context(), message)
	require.NoError(t, err)

	message.Hash = "changed"
	_, err = service.Accept(t.Context(), message)
	require.ErrorIs(t, err, consumer.ErrCollision)
	require.Equal(t, 1, submitter.calls)
}

func TestUncertainSubmissionDoesNotAcknowledge(t *testing.T) {
	t.Parallel()

	events := []string{}
	store := &receiptStore{events: &events}
	submitter := &submitter{events: &events, failure: context.DeadlineExceeded}
	service := consumer.NewService(store, submitter, time.Now)
	message := deletionMessage(t)
	_, err := service.Accept(t.Context(), message)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Empty(t, store.saved.MustGet().Response)

	submitter.failure = nil
	_, err = service.Accept(t.Context(), message)
	require.NoError(t, err)
	require.Equal(t, 1, store.creates)
}

func TestSavedTypedDeletePreservesBinding(t *testing.T) {
	t.Parallel()
	message := deletionMessage(t)
	restored, err := consumer.SavedMessage(consumer.NewReceipt(message), "fixture")
	require.NoError(t, err)
	require.Equal(t, message.ID, restored.ID)
	require.Equal(t, message.LinkID, restored.LinkID)
	require.Equal(t, message.Metadata, restored.Metadata)
}
