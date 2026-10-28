package api

import "context"

type systemHandler struct {
	readiness          func(context.Context) error
	serviceName        string
	applicationVersion string
}

func newSystemHandler(options Options) *systemHandler {
	return &systemHandler{
		readiness: options.Readiness, serviceName: options.ServiceName,
		applicationVersion: options.Version,
	}
}

type statusResponse struct {
	Status string `json:"status"`
}
type versionResponse struct {
	Service string `json:"service"`
	Version string `json:"version"`
}
