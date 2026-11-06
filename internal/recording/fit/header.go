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
	file   *mesgdef.FileId
	err    error
	cancel context.CancelFunc
}

func (listener *identityListener) OnMesg(message proto.Message) {
	if message.Num != typedef.MesgNumFileId {
		return
	}

	listener.err = normalizeUint16Metadata(&message)

	if listener.err == nil {
		listener.file = mesgdef.NewFileId(&message)
	}

	listener.cancel()
}

// Identity inspects only the native File Id message. Full decoding still validates CRC/content.
func Identity(ctx context.Context, reader io.Reader) (*mesgdef.FileId, error) {
	ctx, cancel := context.WithCancel(ctx)

	defer cancel()

	listener := &identityListener{cancel: cancel}
	_, _ = decoder.New(io.LimitReader(reader, 64*1024), decoder.WithBroadcastOnly(),
		decoder.WithFactory(nativeFieldFactory{}), decoder.WithMesgListener(listener),
		decoder.WithLogWriter(io.Discard)).DecodeWithContext(ctx)

	if listener.err != nil {
		return nil, listener.err
	}

	if listener.file == nil || listener.file.Type == typedef.FileInvalid {
		return nil, recording.Invalid("FIT file has no readable file identity")
	}

	return listener.file, nil
}

// IsActivity skips monitoring/settings files without normalizing observations.
func IsActivity(ctx context.Context, reader io.Reader) (bool, error) {
	file, err := Identity(ctx, reader)
	if err != nil {
		return false, err
	}

	return file.Type == typedef.FileActivity, nil
}
