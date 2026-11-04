package ingestion_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type climbOutputs struct{ reference activity.Reference }

func (outputs *climbOutputs) CreateClimbs(_ context.Context, reference activity.Reference) error {
	outputs.reference = reference

	return nil
}

func TestClimbActivityPassesExactSavedSelectionToItsProducer(t *testing.T) {
	t.Parallel()

	outputs := &climbOutputs{}
	steps := ingestion.Activities{Climbs: outputs}
	reference := activity.Reference{ID: uuid.New(), RecordingID: uuid.New(), UserID: uuid.New(), SHA256: "saved"}
	require.NoError(t, steps.CreateClimbs(t.Context(), reference))
	require.Equal(t, reference, outputs.reference)
}
