package processing

import (
	"context"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
)

func (steps *Activities) ReadSource(ctx context.Context,
	owner string,
	reference *gatewayv1.RetainedSource) ([]byte,
	error,
) {
	return steps.readSource(ctx, owner, reference)
}
