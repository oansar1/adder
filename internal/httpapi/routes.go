// Package httpapi wires HTTP routes to their handlers.
package httpapi

import (
	"net/http"

	"adder/internal/httpapi/handler"
)

// NewRouter registers every public route.
func NewRouter(sums *handler.SumHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /add", sums.Add)
	return mux
}
