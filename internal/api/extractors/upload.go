package extractors

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type ImportParams struct {
	UploadID        uuid.UUID `json:"-"                param:"id"`
	AllowDuplicates bool      `json:"allow_duplicates" query:"allow_duplicates"`
}

// Submission binds import parameters for POST submission and GET status requests.
// The upload ID is route-only; the authenticated owner is extracted separately.
func Submission(ctx *echo.Context) (ImportParams, error) {
	var input ImportParams

	err := ctx.Bind(&input)

	return input, err
}
