package activity_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestArchivePayloadBudgetUsesEncodedBytesIncludingEscaping(t *testing.T) {
	t.Parallel()

	value := activity.ArchiveBatch{Entries: []activity.ArchiveEntry{{Filename: "ride.fit"}}}
	require.NoError(t, activity.ValidateArchivePayload(value))
	value.Entries[0].Filename = strings.Repeat("<", activity.MaxArchivePayloadBytes/4)
	data, err := json.Marshal(value.Entries)
	require.NoError(t, err)
	require.Greater(t, len(data), activity.MaxArchivePayloadBytes)
	require.ErrorIs(t, activity.ValidateArchivePayload(value), activity.ErrArchivePayloadTooLarge)
}
