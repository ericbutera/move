package recording_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func decodeCreatorFIT(t *testing.T, file *filedef.Activity) activity.Recording {
	t.Helper()
	result, err := fit.Decode(t.Context(), bytes.NewReader(fitfixtures.EncodeSessions(t, file, false)), source())
	require.NoError(t, err)

	return result
}

func requireCreatorContext(t *testing.T, value activity.Recording, want activity.Context, cycling activity.Sport) {
	t.Helper()
	require.Equal(t, want, value.Summary.Context)

	for _, session := range value.Sessions {
		require.Equal(t, want, session.Context)
	}

	require.Equal(t, cycling, value.Sessions[0].NormalizedSport)
	require.Equal(t, activity.SportRun, value.Sessions[1].NormalizedSport)
}

func TestFITCreatorEvidenceReachesEverySessionAndRouteEligibility(t *testing.T) {
	t.Parallel()
	baseline := decodeCreatorFIT(t, fitfixtures.Sessions())
	expectedLoad := fitness.EstimateSessions(activity.Saved{Summary: baseline.Summary}, baseline.Sessions)
	require.NotNil(t, expectedLoad)

	for _, item := range []struct {
		manufacturer typedef.Manufacturer
		context      activity.Context
		sport        activity.Sport
	}{
		{typedef.ManufacturerZwift, activity.Context{Virtual: new(true)}, activity.SportVirtualRide},
		{typedef.ManufacturerZwiftByte, activity.Context{Virtual: new(true)}, activity.SportVirtualRide},
		{typedef.ManufacturerTrainerRoad, activity.Context{Indoor: new(true)}, activity.SportIndoorTrainerRide},
	} {
		file := fitfixtures.Sessions()
		file.FileId.Manufacturer = item.manufacturer
		value := decodeCreatorFIT(t, file)
		requireCreatorContext(t, value, item.context, item.sport)
		allowed := recording.SupportedSamples(value, value.Summary.Sport, activity.Sport.SupportsCyclingRoute)
		require.NotContains(t, allowed, true)
		require.Equal(t, expectedLoad, fitness.EstimateSessions(activity.Saved{Summary: value.Summary}, value.Sessions))
	}
}

func TestFITAccessoryDoesNotClassifyTheCreator(t *testing.T) {
	t.Parallel()

	const accessoryIndex typedef.DeviceIndex = 1
	for _, index := range []typedef.DeviceIndex{typedef.DeviceIndexCreator, accessoryIndex} {
		file := fitfixtures.Sessions()
		file.FileId.Manufacturer = typedef.ManufacturerGarmin
		device := mesgdef.NewDeviceInfo(nil)
		device.DeviceIndex = index
		device.Manufacturer = typedef.ManufacturerZwift
		file.DeviceInfos = []*mesgdef.DeviceInfo{device}

		value := decodeCreatorFIT(t, file)
		if index == typedef.DeviceIndexCreator {
			requireCreatorContext(t, value, activity.Context{Virtual: new(true)}, activity.SportVirtualRide)
		} else {
			requireCreatorContext(t, value, activity.Context{}, activity.SportRide)
			require.Contains(t, recording.SupportedSamples(value, value.Summary.Sport, activity.Sport.SupportsCyclingRoute), true)
		}
	}
}
