package fit

import (
	"testing"

	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/factory"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func manufacturerFixture(base basetype.BaseType, value proto.Value) proto.Field {
	const fileManufacturerField = 1

	field := factory.StandardFactory().CreateField(typedef.MesgNumFileId, fileManufacturerField)
	baseCopy := *field.FieldBase
	baseCopy.BaseType = base
	field.FieldBase, field.Value = &baseCopy, value

	return field
}

func TestManufacturerPreservesDeclaredInvalidValues(t *testing.T) {
	t.Parallel()

	for _, item := range []struct {
		base  basetype.BaseType
		value proto.Value
		want  uint16
	}{
		{basetype.Enum, proto.Uint8(1), 1},
		{basetype.Uint8, proto.Uint8(basetype.Uint8Invalid), basetype.Uint16Invalid},
		{basetype.Enum, proto.Uint8(basetype.Uint8Invalid), basetype.Uint16Invalid},
		{basetype.Uint16, proto.Uint16(255), 255},
		{basetype.Uint16, proto.Uint16(basetype.Uint16Invalid), basetype.Uint16Invalid},
	} {
		result, err := manufacturerValue(manufacturerFixture(item.base, item.value))
		require.NoError(t, err)
		require.Equal(t, item.want, result.Uint16())
	}
}

func TestManufacturerRejectsArraysAndSignedValues(t *testing.T) {
	t.Parallel()

	array := manufacturerFixture(basetype.Enum, proto.SliceUint8([]uint8{1, 2}))

	array.Array = true
	for _, field := range []proto.Field{array, manufacturerFixture(basetype.Sint8, proto.Int8(1))} {
		_, err := manufacturerValue(field)
		require.Error(t, err)
	}
}
