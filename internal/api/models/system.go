// Package models defines the browser HTTP contract independently of service models.
package models

type EmptyRequest struct{}

type Status struct {
	Status string `json:"status" example:"healthy" doc:"Current service health or readiness state."`
}

type StatusResponse struct{ Body Status }

type Version struct {
	Service string `json:"service" example:"move-api"    doc:"Configured service name."`
	Version string `json:"version" example:"development" doc:"Application build identity."`
}

type VersionResponse struct{ Body Version }
