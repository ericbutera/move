package processing

import (
	"context"
	"errors"
	"strconv"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
)

// Marker verifies provider notifications before normal owner-scoped mutations.
func (steps *Activities) Marker(ctx context.Context, input workflows.Delivery) error {
	activityID := input.ActivityID
	if input.Operation == gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE {
		activityID = 0
	}

	evidence, err := steps.Connections.VerifyAccess(ctx, &gatewayv1.VerifyAccessRequest{
		OwnerId: input.UserID.String(), LinkId: input.LinkID.String(), ActivityId: activityID,
	})
	if err != nil {
		return err
	}

	if input.Operation == gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE {
		if evidence.GetState() == gatewayv1.AccessState_ACCESS_STATE_REVOKED {
			return steps.Accounts.RemoveLink(ctx, input.LinkID)
		}

		return nil
	}

	if evidence.GetState() != gatewayv1.AccessState_ACCESS_STATE_MISSING {
		return nil
	}

	err = steps.Records.DeleteSource(ctx, input.UserID, activity.FormatStrava, strconv.FormatInt(input.ActivityID, 10))
	if errors.Is(err, activity.ErrNotFound) {
		return nil
	}

	return err
}
