package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRegenerationPageRequiresBoundedDistinctSelectedSources(t *testing.T) {
	t.Parallel()

	definition := segment.Reference{ID: uuid.New(), UserID: uuid.New(), CreatedAt: time.Now(), SHA256: "definition", Rematch: true}
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New(), SHA256: "recording"}
	page := segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{reference}}
	require.NoError(t, page.Validate())
	require.NoError(t, (segment.RegenerationHistory{Definition: definition}).Validate())

	for _, change := range []func(*activity.Reference){
		func(value *activity.Reference) { value.ID = uuid.Nil },
		func(value *activity.Reference) { value.UserID = uuid.Nil },
		func(value *activity.Reference) { value.RecordingID = uuid.Nil },
		func(value *activity.Reference) { value.SHA256 = "" },
	} {
		changed := reference
		change(&changed)
		page.Activities = []activity.Reference{changed}
		require.ErrorIs(t, page.Validate(), segment.ErrInvalidReference)
	}

	page.Activities = []activity.Reference{reference, reference}
	require.ErrorIs(t, page.Validate(), segment.ErrInvalidReference)
	page.Activities = nil
	require.ErrorIs(t, page.Validate(), segment.ErrInvalidReference)

	for range 26 {
		changed := reference
		changed.ID = uuid.New()
		page.Activities = append(page.Activities, changed)
	}

	require.ErrorIs(t, page.Validate(), segment.ErrInvalidReference)
	require.ErrorIs(t, (segment.RegenerationHistory{}).Validate(), segment.ErrInvalidReference)
}
