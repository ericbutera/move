package api

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/api/routes"
	"github.com/ericbutera/move/internal/api/routes/account/strava"
	"github.com/labstack/echo/v5"
)

const apiPrefix = "/api"

func newContract(server *echo.Echo) huma.API {
	config := huma.DefaultConfig("Move browser API", "1.0.0")
	config.CreateHooks = nil
	config.Transformers = []huma.Transformer{problem.Sanitize}
	config.Servers = []*huma.Server{{URL: apiPrefix}}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}

	return humaecho.NewWithGroup(server, server.Group(apiPrefix), config)
}

func registerAPI(server *echo.Echo, options Options) huma.API {
	contract := newContract(server)
	routes.RegisterSystem(contract, handlers.NewSystem(options.Readiness, options.ServiceName, options.Version))
	routes.RegisterAuth(contract, options.Auth)
	routes.RegisterAdmin(contract, options.Admin, options.Auth)
	routes.RegisterAdminSegments(contract, options.AdminSegments, options.Auth)
	routes.RegisterWorkflowRuns(contract, options.WorkflowRuns, options.Auth)
	routes.RegisterPreferences(contract, options.Preferences, options.Auth)
	routes.RegisterHeartRateProfiles(contract, options.HeartRateProfiles, options.Auth)
	strava.Register(contract, options.Strava, options.Auth)
	routes.RegisterUploads(contract, options.Uploads, options.Auth)
	routes.RegisterArchives(contract, options.Archives, options.Auth)
	routes.RegisterTransfers(server, contract, options.ArchiveTransfers, options.Auth)
	routes.RegisterActivities(contract, options.Activities, options.Auth)
	routes.RegisterSegments(contract, options.Segments, options.Auth)
	routes.RegisterSegmentViews(contract, options.SegmentViews, options.Auth)
	routes.RegisterMaps(contract, options.Maps, options.Auth)
	routes.RegisterFitness(contract, options.Fitness, options.Auth)
	routes.RegisterReports(contract, options.Reports, options.Auth)
	routes.RegisterActivityJobs(contract, options.ActivityJobs, options.Auth)
	routes.RegisterUserReprocess(contract, options.UserReprocess, options.Auth)

	return contract
}

// OpenAPIDocument exports the runtime registrations without opening external connections.
func OpenAPIDocument() *huma.OpenAPI {
	server := echo.New()

	return registerAPI(server, Options{}).OpenAPI()
}
