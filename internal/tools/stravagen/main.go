// Command stravagen converts the pinned Strava schemas into a local OpenAPI document.
package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"

	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/samber/lo"
)

const (
	contractRoot      = "contracts/strava"
	vendorFile        = contractRoot + "/vendor-swagger.json"
	supplementFile    = contractRoot + "/oauth-webhooks.json"
	modelPattern      = contractRoot + "/vendor/*.json"
	vendorReference   = `https://developers\.strava\.com/swagger/[a-z_]+\.json#/([A-Za-z0-9_]+)`
	localReference    = "#/definitions/$1"
	oauthScheme       = "strava_oauth"
	activityReadScope = "activity:read_all"
	providerOrigin    = "https://www.strava.com"
	streamsPath       = "/api/v3/activities/{id}/streams"
	streamKeys        = "keys"
	formStyle         = "form"
	clientErrorClass  = "4XX"
	serverErrorClass  = "5XX"
	defaultResponse   = "default"
)

func main() {
	document := readJSON[openapi2.T](vendorFile)
	paths := lo.PickByKeys(document.Paths, []string{
		"/athlete", "/athlete/activities", "/activities/{id}", "/activities/{id}/streams",
	})
	document.Paths = lo.MapEntries(paths, func(path string, item *openapi2.PathItem) (string, *openapi2.PathItem) {
		return document.BasePath + path, &openapi2.PathItem{Get: item.Get, Parameters: item.Parameters}
	})
	document.BasePath = ""
	document.Definitions = make(map[string]*openapi2.SchemaRef)

	for _, path := range lo.Must(filepath.Glob(modelPattern)) {
		document.Definitions = lo.Assign(document.Definitions, readJSON[map[string]*openapi2.SchemaRef](path))
	}

	supplement := readJSON[openapi2.T](supplementFile)
	document.Paths = lo.Assign(document.Paths, supplement.Paths)
	document.Definitions = lo.Assign(document.Definitions, supplement.Definitions)
	document.Security = openapi2.SecurityRequirements{{oauthScheme: {activityReadScope}}}
	document.SecurityDefinitions[oauthScheme].AuthorizationURL = providerOrigin + "/oauth/authorize"
	document.SecurityDefinitions[oauthScheme].TokenURL = providerOrigin + "/oauth/token"

	converted := lo.Must(openapi2conv.ToV3(&document))
	parameters := converted.Paths.Value(streamsPath).Get.Parameters
	keys := parameters.GetByInAndName(openapi3.ParameterInQuery, streamKeys)
	keys.Style = formStyle
	keys.Explode = new(false)

	scopeFaultResponses(converted)
	lo.Must0(converted.Validate(context.Background()))
	encoded := lo.Must(json.MarshalIndent(converted, "", "  "))
	lo.Must(os.Stdout.Write(append(encoded, '\n')))
}

func readJSON[T any](path string) T {
	content := lo.Must(os.ReadFile(path))
	content = regexp.MustCompile(vendorReference).ReplaceAll(content, []byte(localReference))
	content = regexp.MustCompile(`"#/([A-Za-z0-9_]+)"`).ReplaceAll(content, []byte(`"#/definitions/$1"`))

	var value T
	lo.Must0(json.Unmarshal(content, &value))

	return value
}

// Fault bodies apply to errors, not to successful bodyless responses.
func scopeFaultResponses(document *openapi3.T) {
	for _, path := range document.Paths.Map() {
		for _, operation := range path.Operations() {
			if fault := operation.Responses.Default(); fault != nil {
				operation.Responses.Set(clientErrorClass, fault)
				operation.Responses.Set(serverErrorClass, fault)
				operation.Responses.Delete(defaultResponse)
			}
		}
	}
}
