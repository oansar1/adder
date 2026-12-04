package dto

// ErrorResponse is returned for any failed request.
type ErrorResponse struct {
	Error string `json:"error"`
}
