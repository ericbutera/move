package files

import (
	"context"
	"errors"
	"io"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/kit/semicircles"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/untyped/mesgnum"
	"github.com/muktihari/fit/proto"
)

func (parsed *extracted) parseFIT(ctx context.Context, reader io.Reader) error {
	dec := decoder.New(reader, decoder.WithMesgListener(parsed), decoder.WithBroadcastOnly())
	if _, err := dec.DecodeWithContext(ctx); err != nil {
		return err
	}
	// A second FIT sequence is another activity; reject rather than silently dropping it.
	_, err := dec.DecodeWithContext(ctx)
	if errors.Is(err, io.EOF) {
		return nil
	}

	return activities.ErrInvalidActivityFile
}

func (parsed *extracted) OnMesg(message proto.Message) {
	switch message.Num {
	case mesgnum.Session:
		session := mesgdef.NewSession(&message)
		parsed.timestamp(session.StartTime)
		parsed.timestamp(session.Timestamp)
		parsed.activityValue.Type = activitytypes.FromFIT(session.Sport, session.SubSport)
		parsed.activityValue.RawType = session.Sport.String() + "/" + session.SubSport.String()
		parsed.activityValue.Timezone = "UTC (FIT)"

		parsed.activities++
		if parsed.activities > 1 {
			parsed.activityValue.Type = activitytypes.Multisport
		}
	case mesgnum.Record:
		record := mesgdef.NewRecord(&message)
		parsed.timestamp(record.Timestamp)
		parsed.point(semicircles.ToDegrees(record.PositionLat), semicircles.ToDegrees(record.PositionLong))
	default:
	}
}
