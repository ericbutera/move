// Package archives builds tiny account-export fixtures without private bulk data.
package archives

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"testing"
	"time"

	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func ZIP(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var output bytes.Buffer

	writer := zip.NewWriter(&output)
	for name, data := range files {
		entry, err := writer.Create(name)
		require.NoError(t, err)
		_, err = entry.Write(data)
		require.NoError(t, err)
	}

	require.NoError(t, writer.Close())

	return output.Bytes()
}

func GZIP(t *testing.T, data []byte) []byte {
	t.Helper()

	var output bytes.Buffer

	writer := gzip.NewWriter(&output)
	_, err := writer.Write(data)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return output.Bytes()
}

// FIT includes the optional Activity message with an unavailable session counter.
func FIT(t *testing.T, kind typedef.File) []byte {
	t.Helper()

	id := mesgdef.NewFileId(nil)
	id.Type = kind

	return FITWithIdentity(t, id)
}

// FITWithIdentity supplies native File Id evidence without private input data.
func FITWithIdentity(t *testing.T, id *mesgdef.FileId) []byte {
	t.Helper()

	session := mesgdef.NewSession(nil)
	session.Sport, session.SubSport = typedef.SportCycling, typedef.SubSportMountain
	session.StartTime = time.Date(2026, time.November, 1, 8, 0, 0, 0, time.UTC)
	session.Timestamp = session.StartTime.Add(time.Minute)
	record := mesgdef.NewRecord(nil)
	record.Timestamp, record.HeartRate = session.StartTime, 130

	messages := []proto.Message{id.ToMesg(nil)}

	if id.Type == typedef.FileActivity {
		summary := mesgdef.NewActivity(nil)
		summary.Timestamp = session.Timestamp
		messages = append(messages, record.ToMesg(nil), session.ToMesg(nil), summary.ToMesg(nil))
	}

	var output bytes.Buffer
	require.NoError(t, encoder.New(&output).Encode(&proto.FIT{Messages: messages}))

	return output.Bytes()
}
