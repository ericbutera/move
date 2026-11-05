package fit

import (
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/factory"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

const (
	manufacturerFieldName = "manufacturer"
	messageIndexFieldName = "message_index"
)

func compactMetadataName(message typedef.MesgNum) string {
	switch message {
	case typedef.MesgNumFileId, typedef.MesgNumDeviceInfo:
		return manufacturerFieldName
	case typedef.MesgNumSession, typedef.MesgNumLap:
		return messageIndexFieldName
	default:
		return ""
	}
}

// The SDK uses the declared base type for unknown fields. Restrict that behavior
// to known manufacturer and message-index metadata, then restore the profile's scalar uint16 below.
// This avoids its zero-padding fallback and preserves one-byte invalid values.
func declaredUint16Metadata(field proto.Field) proto.Field {
	base := *field.FieldBase
	base.Name = factory.NameUnknown
	field.FieldBase = &base

	return field
}

func normalizeUint16Metadata(message *proto.Message) error {
	name := compactMetadataName(message.Num)
	if name == "" {
		return nil
	}

	for index := range message.Fields {
		field := &message.Fields[index]

		expected := factory.StandardFactory().CreateField(message.Num, field.Num)
		if expected.Name != name {
			continue
		}

		value, err := uint16MetadataValue(*field)
		if err != nil {
			return err
		}

		field.FieldBase, field.Value = expected.FieldBase, value
	}

	return nil
}

func uint16MetadataValue(field proto.Field) (proto.Value, error) {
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
			return proto.Value{}, invalidUint16Metadata()
		}
	}

	return proto.Value{}, invalidUint16Metadata()
}

func invalidUint16Metadata() error {
	return recording.Invalid("FIT compact metadata must be a scalar enum, uint8 or uint16")
}
