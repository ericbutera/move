package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSegmentRegenerationRequiresOwnedDistinctImmutableReferences(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	reference := segment.Reference{ID: uuid.New(), UserID: owner, CreatedAt: time.Now(), SHA256: "source", Rematch: true}
	state := segment.Regeneration{RequestedBy: uuid.New(), UserID: owner, Segments: []segment.Reference{reference}}
	require.NoError(t, state.Validate())

	for _, change := range []func(*segment.Reference){
		func(value *segment.Reference) { value.ID = uuid.Nil },
		func(value *segment.Reference) { value.UserID = uuid.New() },
		func(value *segment.Reference) { value.CreatedAt = time.Time{} },
		func(value *segment.Reference) { value.SHA256 = "" },
		func(value *segment.Reference) { value.Rematch = false },
		func(value *segment.Reference) { value.Replacement = &segment.Replacement{} },
	} {
		changed := reference
		change(&changed)
		state.Segments = []segment.Reference{changed}
		require.ErrorIs(t, state.Validate(), segment.ErrInvalidReference)
	}

	state.Segments = []segment.Reference{reference, reference}
	require.ErrorIs(t, state.Validate(), segment.ErrInvalidReference)
	state.Segments = nil
	require.ErrorIs(t, state.Validate(), segment.ErrInvalidReference)
}
