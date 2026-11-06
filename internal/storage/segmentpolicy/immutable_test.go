package segmentpolicy_test

import (
	"context"
	"testing"

	"entgo.io/ent"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segmentpolicy"
	"github.com/stretchr/testify/require"
)

type segmentMutation struct {
	ent.Mutation

	operation       ent.Op
	fields, cleared []string
}

func (mutation segmentMutation) Op() ent.Op              { return mutation.operation }
func (mutation segmentMutation) Fields() []string        { return mutation.fields }
func (mutation segmentMutation) ClearedFields() []string { return mutation.cleared }

func TestSegmentMutationsAllowCreationAndOnlyTitleOrOperationalUpdates(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		name     string
		mutation segmentMutation
		allowed  bool
	}{
		{"create", segmentMutation{operation: ent.OpCreate, fields: []string{"source_uri", "distance_meters"}}, true},
		{"rename", segmentMutation{operation: ent.OpUpdateOne, fields: []string{"title"}}, true},
		{"status", segmentMutation{operation: ent.OpUpdate, fields: []string{"processing_status"}}, true},
		{"delete one", segmentMutation{operation: ent.OpDeleteOne}, false},
		{"delete many", segmentMutation{operation: ent.OpDelete}, false},
		{"replace geometry metadata", segmentMutation{operation: ent.OpUpdateOne, fields: []string{"distance_meters"}}, false},
		{"change owner", segmentMutation{operation: ent.OpUpdate, fields: []string{"user_pid"}}, false},
		{"clear source", segmentMutation{operation: ent.OpUpdate, cleared: []string{"source_uri"}}, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			t.Parallel()

			called := false
			next := ent.MutateFunc(func(context.Context, ent.Mutation) (ent.Value, error) {
				called = true

				return "saved", nil
			})
			result, err := segmentpolicy.ImmutableDefinition(next).Mutate(t.Context(), sample.mutation)

			if sample.allowed {
				require.NoError(t, err)
				require.Equal(t, "saved", result)
			} else {
				require.ErrorIs(t, err, segment.ErrImmutable)
			}

			require.Equal(t, sample.allowed, called)
		})
	}
}
