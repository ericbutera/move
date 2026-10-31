package models

// ActivityUploadRequest carries one complete activity.
type ActivityUploadRequest struct {
	Filename string `query:"filename" minLength:"1" maxLength:"255" example:"ride.gpx" doc:"FIT, TCX or GPX filename."`

	RawBody []byte `contentType:"application/octet-stream" required:"true"`
}
