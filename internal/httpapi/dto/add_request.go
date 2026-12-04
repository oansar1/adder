// Package dto defines the HTTP request and response contract.
package dto

// AddRequest is the body of POST /add.
type AddRequest struct {
	Numbers []float64 `json:"numbers"`
}
