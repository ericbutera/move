package fit

import (
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/factory"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

const manufacturerFieldName = "manufacturer"

func manufacturerMessage(message typedef.MesgNum) bool {
	return message == typedef.MesgNumFileId || message == typedef.MesgNumDeviceInfo
}

// The SDK uses the declared base type for unknown fields. Restrict that behavior
// to manufacturer metadata, then restore the profile's scalar uint16 below.
// This avoids its zero-padding fallback and preserves one-byte invalid values.
func declaredManufacturer(field proto.Field) proto.Field {
	base := *field.FieldBase
	base.Name = factory.NameUnknown
	field.FieldBase = &base

	return field
}

func normalizeManufacturer(message *proto.Message) error {
	if !manufacturerMessage(message.Num) {
		return nil
	}

	for index := range message.Fields {
		field := &message.Fields[index]

		expected := factory.StandardFactory().CreateField(message.Num, field.Num)
		if expected.Name != manufacturerFieldName {
			continue
		}

		value, err := manufacturerValue(*field)
		if err != nil {
			return err
		}

		field.FieldBase, field.Value = expected.FieldBase, value
	}

	return nil
}

func manufacturerValue(field proto.Field) (proto.Value, error) {
	if !field.Array {
		switch field.BaseType {
		case basetype.Enum, basetype.Uint8:
			if field.Value.Type() == proto.TypeUint8 {
				value := uint16(field.Value.Uint8())
				if field.Value.Uint8() == basetype.Uint8Invalid {
					value = basetype.Uint16Invalid
				}

				return proto.Uint16(value), nil
			}
		case basetype.Uint16:
			if field.Value.Type() == proto.TypeUint16 {
				return field.Value, nil
			}
		default:
			return proto.Value{}, invalidManufacturer()
		}
	}

	return proto.Value{}, invalidManufacturer()
}

func invalidManufacturer() error {
	return recording.Invalid("FIT manufacturer must be a scalar enum, uint8 or uint16")
}
