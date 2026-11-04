package processing_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/integrations/strava/processing"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type providerEvidence struct {
	gatewayv1.ConnectionServiceClient

	state gatewayv1.AccessState
}

func (client providerEvidence) VerifyAccess(context.Context, *gatewayv1.VerifyAccessRequest,
	...grpc.CallOption,
) (*gatewayv1.VerifyAccessResponse, error) {
	return &gatewayv1.VerifyAccessResponse{State: client.state}, nil
}

type markerRecords struct{ actions []string }

func (records *markerRecords) DeleteSource(_ context.Context, owner uuid.UUID, source, sourceID string) error {
	records.actions = append(records.actions, "delete/"+owner.String()+"/"+source+"/"+sourceID)

	return nil
}

func (records *markerRecords) RemoveLink(_ context.Context, link uuid.UUID) error {
	records.actions = append(records.actions, "unlink/"+link.String())

	return nil
}

func TestProviderMarkersUseNormalAccountAndActivityOperations(t *testing.T) {
	t.Parallel()

	owner, link := uuid.New(), uuid.New()
	for _, test := range []struct {
		name      string
		operation gatewayv1.EventOperation
		evidence  gatewayv1.AccessState
		expected  []string
	}{
		{
			"missing activity", gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY,
			gatewayv1.AccessState_ACCESS_STATE_MISSING,
			[]string{"delete/" + owner.String() + "/strava/12"},
		},
		{
			"revoked authorization", gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE,
			gatewayv1.AccessState_ACCESS_STATE_REVOKED,
			[]string{"unlink/" + link.String()},
		},
		{
			"accessible activity", gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY,
			gatewayv1.AccessState_ACCESS_STATE_ACCESSIBLE, nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			records := new(markerRecords)
			steps := &processing.Activities{
				Connections: providerEvidence{state: test.evidence}, Accounts: records, Records: records,
			}
			input := workflows.Delivery{Operation: test.operation}
			input.UserID, input.LinkID, input.ActivityID = owner, link, 12
			err := steps.Marker(t.Context(), input)
			require.NoError(t, err)
			require.Equal(t, test.expected, records.actions)
		})
	}
}
