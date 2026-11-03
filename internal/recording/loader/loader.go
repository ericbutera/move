// Package loader selects the canonical native recording decoder for every consumer.
package loader

import (
	"context"
	"io"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
)

type Parser func(io.Reader, activity.Import) (activity.Recording, error)

// Samples selects one decoder without deriving summaries or changing source observations.
func Samples(ctx context.Context, extension string) (Parser, error) {
	switch strings.ToLower(extension) {
	case activity.ExtensionFIT:
		return func(reader io.Reader, source activity.Import) (activity.Recording, error) {
			return fit.DecodeSamples(ctx, reader, source)
		}, nil
	case activity.ExtensionGPX:
		return gpx.DecodeSamples, nil
	case activity.ExtensionTCX:
		return tcx.DecodeSamples, nil
	default:
		return nil, recording.Invalid("unsupported recording format")
	}
}
