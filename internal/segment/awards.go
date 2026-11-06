package segment

import (
	"math"
	"slices"
)

const (
	AwardNone                = ""
	AwardFirst               = "first"
	AwardPersonalBest        = "personal-best"
	AwardMatchedBest         = "matched-best"
	AwardSecondBest          = "second-best"
	AwardThirdBest           = "third-best"
	AwardTopTen              = "top-ten"
	PersonalAchievementLimit = 10
)

// PersonalAchievement is the immutable position earned when an effort is processed.
type PersonalAchievement struct {
	Rank int
	Kind string
}

// PersonalRecords retains only the ten times needed to rank the next effort.
type PersonalRecords struct{ seconds []float64 }

func (records *PersonalRecords) Award(seconds float64) PersonalAchievement {
	if !validDuration(seconds) {
		return PersonalAchievement{}
	}

	first := len(records.seconds) == 0
	tied := !first && seconds == records.seconds[0]
	index, _ := slices.BinarySearch(records.seconds, seconds)
	rank := index + 1
	records.seconds = slices.Insert(records.seconds, index, seconds)
	records.seconds = records.seconds[:min(len(records.seconds), PersonalAchievementLimit)]

	if rank > PersonalAchievementLimit {
		return PersonalAchievement{}
	}

	return PersonalAchievement{Rank: rank, Kind: personalAwardKind(rank, first, tied)}
}

func personalAwardKind(rank int, first, tied bool) string {
	switch rank {
	case 1:
		if first {
			return AwardFirst
		}

		if tied {
			return AwardMatchedBest
		}

		return AwardPersonalBest
	case 2:
		return AwardSecondBest
	case 3:
		return AwardThirdBest
	default:
		return AwardTopTen
	}
}

func PersonalRecordsFrom(seconds []float64) PersonalRecords {
	var records PersonalRecords

	for _, value := range seconds {
		records.Award(value)
	}

	return records
}

func validDuration(seconds float64) bool {
	return seconds > 0 && !math.IsNaN(seconds) && !math.IsInf(seconds, 0)
}
