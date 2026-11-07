package recording

import (
	"math"

	common "github.com/ericbutera/move/internal/recording"
)

func utcOffsetSeconds(seconds float64) (int, error) {
	if math.Trunc(seconds) != seconds || math.Abs(seconds) > 24*60*60 {
		return 0, common.Invalid("invalid Strava UTC offset")
	}

	return int(seconds), nil
}
