package ingestion_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type tenantPages struct {
	ingestion.SegmentOutputs

	owner, after uuid.UUID
	global       bool
}

func (pages *tenantPages) ActivityPage(_ context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
	pages.owner, pages.after = owner, after

	return []activity.Reference{{UserID: owner}}, nil
}

func (pages *tenantPages) GlobalActivityPage(_ context.Context, after uuid.UUID) ([]activity.Reference, error) {
	pages.after, pages.global = after, true

	return []activity.Reference{{UserID: uuid.New()}}, nil
}

func (pages *tenantPages) DefinitionIDs(_ context.Context, owner, after uuid.UUID) ([]uuid.UUID, error) {
	pages.owner, pages.after = owner, after

	return []uuid.UUID{owner}, nil
}

func (pages *tenantPages) GlobalDefinitionIDs(_ context.Context, after uuid.UUID) ([]uuid.UUID, error) {
	pages.after, pages.global = after, true

	return []uuid.UUID{after}, nil
}

func TestMaintenanceAndGlobalMatchingUseDifferentRepositoryScopes(t *testing.T) {
	t.Parallel()

	owner, after := uuid.New(), uuid.New()
	pages := &tenantPages{}
	steps := ingestion.Activities{Segments: pages}
	references, err := steps.ListSegmentActivities(t.Context(), owner, after)
	require.NoError(t, err)
	require.Equal(t, owner, pages.owner)
	require.Equal(t, after, pages.after)
	require.Equal(t, owner, references[0].UserID)
	require.False(t, pages.global)
	_, err = steps.ListSegmentDefinitions(t.Context(), owner, after)
	require.NoError(t, err)
	require.Equal(t, owner, pages.owner)
	_, err = steps.ListGlobalSegmentActivities(t.Context(), after)
	require.NoError(t, err)
	require.True(t, pages.global)
	pages.global = false
	_, err = steps.ListGlobalSegmentDefinitions(t.Context(), after)
	require.NoError(t, err)
	require.True(t, pages.global)
	require.Equal(t, after, pages.after)
}
