package fit

import (
	"context"
	"io"

	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

type identityListener struct {
	found  bool
	kind   typedef.File
	cancel context.CancelFunc
}

func (listener *identityListener) OnMesg(message proto.Message) {
	if message.Num == typedef.MesgNumFileId {
		listener.found = true
		listener.kind = mesgdef.NewFileId(&message).Type
		listener.cancel()
	}
}

// IsActivity inspects only the FIT file identity so monitoring/settings files can be skipped.
// It does not normalize samples or replace Decode's CRC/content validation.
func IsActivity(ctx context.Context, reader io.Reader) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	listener := &identityListener{cancel: cancel}

	_, _ = decoder.New(io.LimitReader(reader, 64*1024), decoder.WithBroadcastOnly(),
		decoder.WithMesgListener(listener), decoder.WithLogWriter(io.Discard)).DecodeWithContext(ctx)
	if !listener.found || listener.kind == typedef.FileInvalid {
		return false, recording.Invalid("FIT file has no readable file identity")
	}

	return listener.kind == typedef.FileActivity, nil
}
