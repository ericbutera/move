package models

// ActivityUploadRequest carries one uploaded file and its client filename.
type ActivityUploadRequest struct {
	Filename string `query:"filename"                       minLength:"1"   maxLength:"255" example:"ride.gpx"`
	RawBody  []byte `contentType:"application/octet-stream" required:"true"`
}

// ActivityUploadResponse confirms that upload storage and enqueueing succeeded.
type ActivityUploadResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Activity string `json:"activity" doc:"Uploaded activity reference."`
	}
}
