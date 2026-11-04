package activity

import "github.com/google/uuid"

const SourceFile = "file"

// SourceName identifies the input origin. Native uploads default to "file".
func (source Import) SourceName() string {
	if source.Source == "" {
		return SourceFile
	}

	return source.Source
}
func (source Source) SourceName() string { return Import(source).SourceName() }

// ActivityID uses a producer's stable ID when supplied; file imports use their original hash.
// For example Source="strava", SourceID="12345" identifies that owner's Strava activity.
func (source Import) ActivityID() uuid.UUID {
	if source.SourceID != "" {
		return uuid.NewSHA1(source.UserID, []byte(source.SourceName()+"/"+source.SourceID))
	}

	return ID(source.UserID, source.SHA256)
}
func (source Source) ActivityID() uuid.UUID { return Import(source).ActivityID() }
