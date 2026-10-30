// Command openapigen exports Move's browser contract without starting the application.
package main

import (
	"encoding/json"
	"os"

	"github.com/ericbutera/move/internal/api"
	"github.com/samber/lo"
)

func main() {
	document := lo.Must(json.MarshalIndent(api.OpenAPIDocument(), "", "  "))
	lo.Must(os.Stdout.Write(append(document, '\n')))
}
