package archive

import (
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activitytypes"
	bulkarchive "github.com/ericbutera/move/internal/bulk/archive"
	strava "github.com/ericbutera/move/internal/integrations/strava/activitytype"
)

// ExtractMetadata reads metadata supplied by a Strava phone export, never samples.
func ExtractMetadata(reader io.Reader) (activityimport.Metadata, error) {
	var activity struct {
		Metadata struct {
			Name    string      `json:"activity_name"`
			Type    strava.Type `json:"activity_type"`
			Start   string      `json:"start_date"`
			Elapsed int64       `json:"elapsed_time"`
		} `json:"metadata"`
	}

	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&activity); err != nil {
		return activityimport.Metadata{}, err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return activityimport.Metadata{}, bulkarchive.ErrArchive
	}

	started, err := time.Parse(time.RFC3339, activity.Metadata.Start)
	if err != nil || activity.Metadata.Elapsed < 0 || activity.Metadata.Elapsed > int64((365*24*time.Hour)/time.Second) {
		return activityimport.Metadata{}, bulkarchive.ErrArchive
	}

	return activityimport.Metadata{
		Title: activity.Metadata.Name, Start: started,
		End:     started.Add(time.Duration(activity.Metadata.Elapsed) * time.Second),
		Type:    activitytypes.NewRegistry().FromStrava(activity.Metadata.Type, ""),
		RawType: string(activity.Metadata.Type), Timezone: started.Format("Z07:00"),
	}, nil
}
