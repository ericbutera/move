// Package fitfixtures encodes small native FIT messages for unit and SQL fixtures.
package fitfixtures

import (
	"bytes"
	"testing"

	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func Encode(t *testing.T, messages []proto.Message) []byte {
	t.Helper()

	var data bytes.Buffer
	require.NoError(t, encoder.New(&data).Encode(&proto.FIT{Messages: messages}))

	return data.Bytes()
}
