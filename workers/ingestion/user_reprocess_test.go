package ingestion_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

func TestUserReprocessPreparationFencesOwnerAndSelection(t *testing.T) {
	t.Parallel()

	reference := activity.Reference{UserID: uuid.New(), ID: uuid.New(), RecordingID: uuid.New()}
	source := &replacementStore{current: activity.Replacement{Source: activity.Import{UserID: reference.UserID}, Expected: reference}}
	steps := ingestion.Activities{Replacements: source}
	replacement, err := steps.PrepareUserReprocess(t.Context(), reference)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, replacement.RecordingID)
	require.NotEqual(t, reference.RecordingID, replacement.RecordingID)
	expected := reference
	require.Equal(t, expected, replacement.Expected)

	for _, changed := range []activity.Reference{{ID: reference.ID, UserID: uuid.New()}, {ID: reference.ID, UserID: reference.UserID, RecordingID: uuid.New()}} {
		_, err = steps.PrepareUserReprocess(t.Context(), changed)

		var failure *temporal.ApplicationError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, "UserReprocessSkipped", failure.Type())
	}
}
