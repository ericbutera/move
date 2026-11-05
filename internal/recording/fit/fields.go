package fit

import (
	"github.com/muktihari/fit/profile/factory"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

type nativeFieldFactory struct{}

// CreateField prevents SDK legacy-field expansion from overwriting native enhanced
// speed and altitude. Move already falls back to the legacy fields explicitly.
// Other expansion, including compressed speed/distance records, stays enabled.
func (nativeFieldFactory) CreateField(message typedef.MesgNum, number byte) proto.Field {
	field := factory.StandardFactory().CreateField(message, number)
	if name := compactMetadataName(message); name != "" && field.Name == name {
		return declaredUint16Metadata(field)
	}

	switch message {
	case typedef.MesgNumLap, typedef.MesgNumSession:
		if field.Name == "avg_speed" || field.Name == "max_speed" {
			return withoutExpansion(field)
		}
	case typedef.MesgNumRecord:
		if field.Name == "speed" || field.Name == "altitude" {
			return withoutExpansion(field)
		}
	default:
		return field
	}

	return field
}

func withoutExpansion(field proto.Field) proto.Field {
	base := *field.FieldBase
	base.Components = nil
	field.FieldBase = &base

	return field
}
