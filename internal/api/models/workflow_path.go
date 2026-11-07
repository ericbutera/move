package models

import "net/url"

// Decode restores one URL path encoding layer; workflow IDs may contain slashes or percent signs.
func (request WorkflowRunRequest) Decode() (WorkflowRunRequest, error) {
	decoded, err := url.PathUnescape(request.WorkflowID)
	if err != nil {
		return request, ErrWorkflowFilter
	}

	request.WorkflowID = decoded

	return request, nil
}
