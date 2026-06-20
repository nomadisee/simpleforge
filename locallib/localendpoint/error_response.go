package localendpoint

// ErrorResponse is the public JSON error contract written by WriteError.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody describes a normalized SimpleForge API error.
type ErrorBody struct {
	Status     int    `json:"status" example:"400"`
	Kind       string `json:"kind" example:"bad_request"`
	Message    string `json:"message" example:"invalid JSON request body"`
	Suggestion string `json:"suggestion" example:"inspect request for syntax errors"`
}
