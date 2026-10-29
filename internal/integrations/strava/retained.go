package strava

import (
	"time"

	"github.com/google/uuid"
)

type Credentials struct {
	OwnerID      uuid.UUID
	ConnectionID uuid.UUID
	AthleteID    int64
	AccessToken  string
	ExpiresAt    time.Time
}

type SourceReference struct {
	OwnerID            uuid.UUID `json:"owner_id"`
	ConnectionID       uuid.UUID `json:"connection_id"`
	ProviderActivityID int64     `json:"provider_activity_id"`
	SourceID           uuid.UUID `json:"source_id"`
	Revision           string    `json:"revision"`
}

type CaptureBodyStreamsStatus string

const (
	Available   CaptureBodyStreamsStatus = "available"
	Unavailable CaptureBodyStreamsStatus = "unavailable"
	Manual      CaptureBodyStreamsStatus = "manual"
)

type CaptureBody struct {
	ActivityBody  []byte
	StreamsBody   *[]byte
	StreamsStatus CaptureBodyStreamsStatus
}
