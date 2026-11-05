package fit

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/typedef"
)

// Creator evidence applies to every native leg. Accessory identity cannot classify a recording.
func (result *builder) creatorContext(file *filedef.Activity) {
	context := manufacturerContext(file.FileId.Manufacturer)
	for _, device := range file.DeviceInfos {
		if device.DeviceIndex == typedef.DeviceIndexCreator {
			context.Merge(manufacturerContext(device.Manufacturer))
		}
	}

	result.Summary.Context.Merge(context)

	result.Summary.Sport = result.Summary.Sport.InContext(result.Summary.Context)
	for index := range result.Sessions {
		session := &result.Sessions[index]
		session.Context.Merge(context)
		session.NormalizedSport = session.NormalizedSport.InContext(session.Context)
	}
}

func manufacturerContext(manufacturer typedef.Manufacturer) activity.Context {
	switch manufacturer {
	case typedef.ManufacturerZwift, typedef.ManufacturerZwiftByte:
		return activity.Context{Virtual: new(true)}
	case typedef.ManufacturerTrainerRoad:
		return activity.Context{Indoor: new(true)}
	default:
		return activity.Context{}
	}
}
