package fitfixtures

import (
	"testing"
	"time"

	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

// Sessions has two native legs sharing a rounded boundary and one trailing observation.
func Sessions() *filedef.Activity {
	file := filedef.NewActivity()
	start := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)

	for i, sport := range []typedef.Sport{typedef.SportCycling, typedef.SportRunning} {
		session := mesgdef.NewSession(nil)
		session.StartTime = start.Add(time.Duration(i) * time.Minute)
		session.Timestamp = start
		session.Sport, session.SubSport = sport, typedef.SubSportGeneric
		session.MessageIndex, session.FirstLapIndex, session.NumLaps = typedef.MessageIndex(i), uint16(i), 1
		session.TotalElapsedTime, session.TotalTimerTime = 60250+uint32(i)*250, 50000+uint32(i)*5000
		session.TotalDistance, session.TotalCalories = 20000+uint32(i)*10000, 10+uint16(i)*10
		session.TotalAscent, session.TotalDescent = 20+uint16(i)*40, 10+uint16(i)*10
		session.AvgHeartRate, session.MaxHeartRate = 140+uint8(i)*20, 180+uint8(i)*10
		file.Sessions = append(file.Sessions, session)
		lap := mesgdef.NewLap(nil)
		lap.StartTime, lap.Timestamp = session.StartTime, start
		lap.TotalElapsedTime, lap.TotalTimerTime = session.TotalElapsedTime, session.TotalTimerTime
		lap.MessageIndex = typedef.MessageIndex(i)
		file.Laps = append(file.Laps, lap)
	}

	for i, seconds := range []int{0, 20, 40, 60, 80, 100, 121} {
		record := mesgdef.NewRecord(nil)
		record.Timestamp = start.Add(time.Duration(seconds) * time.Second)
		record.Distance = uint32(i) * 5000
		record.PositionLat, record.PositionLong = semicircles(44.0+float64(i)*0.0001), semicircles(-85)
		record.EnhancedAltitude = uint32(3500 + i*100)
		record.HeartRate = 140 + uint8(i)
		file.Records = append(file.Records, record)
	}

	for _, seconds := range []int{0, 60, 121} {
		event := mesgdef.NewEvent(nil)
		event.Timestamp = start.Add(time.Duration(seconds) * time.Second)
		event.Event, event.EventType = typedef.EventTimer, typedef.EventTypeStart
		file.Events = append(file.Events, event)
	}

	file.Activity = mesgdef.NewActivity(nil)
	file.Activity.NumSessions, file.Activity.TotalTimerTime = 2, 105000

	return file
}

func EncodeSessions(t *testing.T, file *filedef.Activity, summaryFirst bool) []byte {
	t.Helper()

	summaries := make([]proto.Message, 0, 1+len(file.Sessions)+len(file.Laps))

	summaries = append(summaries, file.Activity.ToMesg(nil))
	for _, session := range file.Sessions {
		summaries = append(summaries, session.ToMesg(nil))
	}

	for _, lap := range file.Laps {
		summaries = append(summaries, lap.ToMesg(nil))
	}

	messages := []proto.Message{file.FileId.ToMesg(nil)}
	for _, device := range file.DeviceInfos {
		messages = append(messages, device.ToMesg(nil))
	}

	if summaryFirst {
		messages = append(messages, summaries...)
	}

	for _, record := range file.Records {
		messages = append(messages, record.ToMesg(nil))
	}

	for _, event := range file.Events {
		messages = append(messages, event.ToMesg(nil))
	}

	if !summaryFirst {
		messages = append(messages, summaries...)
	}

	return Encode(t, messages)
}

func semicircles(degrees float64) int32 { return int32(degrees * (1 << 31) / 180) }
