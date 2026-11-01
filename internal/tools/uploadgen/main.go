// Command uploadgen exports the manual-upload file types for the browser.
package main

import (
	"encoding/json"
	"os"

	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
)

func main() {
	data := lo.Must(json.MarshalIndent(uploads.ManualUploadExtensions(), "", "  "))
	lo.Must(os.Stdout.Write(append(data, '\n')))
}
