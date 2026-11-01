package strava

import (
	"strconv"

	"github.com/ericbutera/move/internal/integrations/strava/account"
)

type UserConnection struct {
	AthleteID string `json:"athlete_id" pattern:"^[1-9][0-9]*$" doc:"Strava athlete ID."`
}

type NullableUserConnection struct {
	UserConnection

	_ struct{} `nullable:"true"`
}

type ConnectionStatus struct {
	Disconnecting bool                    `json:"disconnecting" doc:"Strava disconnect cleanup is pending."`
	Available     bool                    `json:"available"     doc:"Whether new Strava authorizations are enabled."`
	Connection    *NullableUserConnection `json:"connection"    doc:"Saved confirmed connection, or null."`
}

type ConnectionStatusResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         ConnectionStatus
}

func NewUserConnection(value account.Connection) UserConnection {
	return UserConnection{AthleteID: strconv.FormatInt(value.AthleteID, 10)}
}

func NewConnectionStatus(value account.Status) ConnectionStatus {
	result := ConnectionStatus{Available: value.Available, Disconnecting: value.Disconnecting}
	if value.Connection != nil {
		mapped := NewUserConnection(*value.Connection)
		result.Connection = &NullableUserConnection{UserConnection: mapped}
	}

	return result
}

type DisconnectResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
}
