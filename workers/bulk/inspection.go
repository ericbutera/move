package bulk

import (
	"archive/zip"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/archive"
	strava "github.com/ericbutera/move/internal/integrations/strava/archive"
)

// DetectProvider requires one unambiguous provider layout, independent of the archive filename.
func DetectProvider(reader *zip.Reader) (bulk.Provider, error) {
	if err := archive.ValidateMembers(reader); err != nil {
		return "", err
	}

	index, err := strava.FindIndex(reader)
	if err != nil {
		return "", err
	}

	garminLayout := garmin.Matches(reader)
	if garminLayout == (index >= 0) {
		return "", archive.ErrArchive
	}

	if garminLayout {
		return bulk.Garmin, nil
	}

	return bulk.Strava, nil
}
