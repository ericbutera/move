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
