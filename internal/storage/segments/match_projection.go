package segments

import (
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
)

type matchProjection struct {
	efforts []segment.Effort
	route   recording.WindowRouteResult
}

func (input matchingInput) match(definition segment.Definition) (matchProjection, error) {
	efforts := segment.Match(definition, input.observations)
	if err := segment.MeasureEfforts(input.samples, input.decisions, efforts); err != nil {
		return matchProjection{}, err
	}

	windows := make([][2]int, 0, len(efforts))
	for _, effort := range efforts {
		windows = append(windows, [2]int{effort.FirstSample, effort.LastSample})
	}

	route, err := recording.WindowRoute(input.samples, input.decisions, windows...)

	return matchProjection{efforts: efforts, route: route}, err
}
