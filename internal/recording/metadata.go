package recording

import (
	"strings"

	"github.com/ericbutera/move/internal/activity"
)

// Enrich applies explicitly linked provider metadata without replacing native totals or user edits.
// The immutable metadata reference remains on the source for later reprocessing.
func Enrich(value *activity.Recording, metadata activity.SourceMetadata) {
	if title := strings.TrimSpace(metadata.Title); title != "" {
		value.Summary.Title = title
	}

	fields := value.TypeFields
	fields.Provider = string(metadata.Provider)

	fields.SportType = metadata.SportType
	if metadata.Trainer != nil {
		fields.Trainer = metadata.Trainer
	}

	context, assisted := value.Summary.Context, value.Summary.Assisted
	value.SetType(fields)

	if value.Summary.Context.Indoor == nil {
		value.Summary.Context.Indoor = context.Indoor
	}

	if value.Summary.Context.Virtual == nil {
		value.Summary.Context.Virtual = context.Virtual
	}

	if value.Summary.Context.Outdoor == nil {
		value.Summary.Context.Outdoor = context.Outdoor
	}

	if value.Summary.Assisted == nil {
		value.Summary.Assisted = assisted
	}

	if name := strings.TrimSpace(metadata.LocationName); name != "" && value.Summary.LocationName == nil {
		value.Summary.LocationName = new(name)
		value.Summary.LocationSource = new(string(metadata.Provider) + "/archive")
	}

	if value.Summary.Metrics.Provenance == nil {
		value.Summary.Metrics.Provenance = map[string]string{}
	}

	if value.Kind == activity.KindActivity {
		SetMetric(&value.Summary.Metrics.Moving, Nonnegative(metadata.MovingSeconds),
			"moving", string(metadata.Provider)+"/archive", &value.Summary.Metrics)
	}
}
