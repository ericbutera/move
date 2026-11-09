package fixtures_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestEffortReferencesPreserveAllOwnerSuppliedRows(t *testing.T) {
	t.Parallel()

	corpus := fixtures.SegmentEffortReferences(t)
	require.Equal(t, "2026-11-09", corpus.CapturedOn)
	require.Equal(t, fixtures.ReferenceAthlete{ID: "35999641", Name: "Eric Butera"}, corpus.Athlete)
	require.Equal(t, "native_recording_samples", corpus.TimingPolicy)

	expected := map[string]int{"minus_g": 43, "jam_sesh": 69, "southerly_grinder_grail": 30, "saplings_2": 37, "f_bomb_out": 67}
	require.Len(t, corpus.Segments, len(expected))

	total, linked := 0, 0
	seen := map[string]bool{}

	for _, reference := range corpus.Segments {
		require.Contains(t, expected, reference.Key)
		require.False(t, seen[reference.Key], "duplicate segment identity")
		seen[reference.Key] = true
		require.NotEmpty(t, reference.Title)
		require.True(t, reference.MatchRequired)
		require.Equal(t, reference.Key == "f_bomb_out", reference.Critical)
		require.Len(t, reference.Efforts, expected[reference.Key])
		assertReferenceRows(t, reference.Efforts)

		total += len(reference.Efforts)
		for _, effort := range reference.Efforts {
			if effort.NativeWindow != nil {
				linked++
			}
		}
	}

	require.Equal(t, 246, total)
	require.Equal(t, 7, linked, "native source coverage must remain explicit")
}

func assertReferenceRows(t *testing.T, efforts []fixtures.EffortReference) {
	t.Helper()

	previous, rank := -1, 0

	for index, effort := range efforts {
		require.Positive(t, effort.ElapsedSeconds)
		require.GreaterOrEqual(t, effort.ElapsedSeconds, previous)

		if effort.ElapsedSeconds != previous {
			rank = index + 1
		}

		require.Equal(t, rank, effort.Rank, "preserve competition ranks, including ties")
		id, err := strconv.ParseUint(effort.ActivityID, 10, 64)
		require.NoError(t, err)
		require.Positive(t, id)

		date, err := time.Parse(time.DateOnly, effort.Date)
		require.NoError(t, err)
		require.Equal(t, effort.Date, date.Format(time.DateOnly))
		require.Positive(t, effort.SpeedMPH)

		previous = effort.ElapsedSeconds
	}
}

func TestEffortReferencesKeepRepeatedAttemptsAndIndependentSensorValues(t *testing.T) {
	t.Parallel()

	corpus := fixtures.SegmentEffortReferences(t)
	repeated := []fixtures.EffortReference{}

	for _, effort := range referenceSegment(t, corpus, "minus_g").Efforts {
		if effort.ActivityID == "19755555392" {
			repeated = append(repeated, effort)
		}
	}

	require.Len(t, repeated, 2)
	require.Equal(t, []int{96, 115}, []int{repeated[0].ElapsedSeconds, repeated[1].ElapsedSeconds})
	require.Equal(t, []int{7, 23}, []int{repeated[0].Rank, repeated[1].Rank})
	require.Equal(t, new(169), repeated[0].HeartRateBPM)
	require.Equal(t, new(140), repeated[1].HeartRateBPM)

	jam := referenceEffort(t, referenceSegment(t, corpus, "jam_sesh"), "5612837809")
	out := referenceEffort(t, referenceSegment(t, corpus, "f_bomb_out"), "5612837809")
	require.Nil(t, jam.HeartRateBPM)
	require.Nil(t, out.HeartRateBPM)
	require.Equal(t, new(78), jam.PowerWatts)
	require.Equal(t, new(89), out.PowerWatts)
	require.Equal(t, 331, jam.ElapsedSeconds)
	require.Equal(t, 557, out.ElapsedSeconds)

	earliest := referenceEffort(t, referenceSegment(t, corpus, "saplings_2"), "1957247957")
	require.Equal(t, "2018-11-10", earliest.Date)
	require.Equal(t, 1000, earliest.ElapsedSeconds)
	require.Nil(t, earliest.HeartRateBPM)
	require.Nil(t, earliest.PowerWatts)
}

func referenceSegment(t *testing.T, corpus fixtures.EffortReferences, key string) fixtures.SegmentEffortReference {
	t.Helper()

	for _, reference := range corpus.Segments {
		if reference.Key == key {
			return reference
		}
	}

	t.Fatalf("missing segment reference %s", key)

	return fixtures.SegmentEffortReference{}
}

func referenceEffort(t *testing.T, reference fixtures.SegmentEffortReference, id string) fixtures.EffortReference {
	t.Helper()

	for _, effort := range reference.Efforts {
		if effort.ActivityID == id {
			return effort
		}
	}

	t.Fatalf("missing effort reference %s", id)

	return fixtures.EffortReference{}
}
