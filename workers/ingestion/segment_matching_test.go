package ingestion_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type matchingStorage struct {
	ingestion.SegmentOutputs

	ensured, rematched bool
}

func (s *matchingStorage) EnsureDefinition(context.Context, activity.Reference, uuid.UUID) error {
	s.ensured = true

	return nil
}

func (s *matchingStorage) MatchDefinition(context.Context, activity.Reference, uuid.UUID) error {
	s.rematched = true

	return nil
}

func TestMatchingActivitiesDistinguishBackfillFromExplicitRematch(t *testing.T) {
	t.Parallel()

	for _, force := range []bool{false, true} {
		storage := &matchingStorage{}

		steps := ingestion.Activities{Segments: storage}
		if force {
			require.NoError(t, steps.RematchSegment(t.Context(), activity.Reference{}, uuid.New()))
		} else {
			require.NoError(t, steps.MatchSegment(t.Context(), activity.Reference{}, uuid.New()))
		}

		require.Equal(t, force, storage.rematched)
		require.Equal(t, !force, storage.ensured)
	}
}
