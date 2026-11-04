package ingestion_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type zoneOutputs struct{ reference activity.Reference }

func (outputs *zoneOutputs) CreateHeartRateZones(_ context.Context, reference activity.Reference) error {
	outputs.reference = reference

	return nil
}

func TestZoneActivityPassesExactSavedSelectionToItsProducer(t *testing.T) {
	t.Parallel()

	outputs := &zoneOutputs{}
	steps := ingestion.Activities{HeartRateZones: outputs}
	reference := activity.Reference{ID: uuid.New(), RecordingID: uuid.New(), UserID: uuid.New(), SHA256: "saved"}
	require.NoError(t, steps.CreateHeartRateZones(t.Context(), reference))
	require.Equal(t, reference, outputs.reference)
}
