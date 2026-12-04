// Package handler contains thin HTTP adapters over the service layer.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"adder/internal/apperrors"
	"adder/internal/httpapi/dto"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// Adder is the service operation SumHandler depends on.
type Adder interface {
	Add(ctx context.Context, numbers []float64) (float64, error)
}

// SumHandler serves the add endpoint.
type SumHandler struct {
	adder Adder
}

// NewSumHandler creates a SumHandler backed by the given Adder.
func NewSumHandler(adder Adder) *SumHandler {
	return &SumHandler{adder: adder}
}

// Add handles POST /add: decode the request, call the service, encode the result.
func (h *SumHandler) Add(w http.ResponseWriter, r *http.Request) {
	req, err := decodeAddRequest(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "request body must be JSON like {\"numbers\": [1, 2, 3]}")
		return
	}

	total, err := h.adder.Add(r.Context(), req.Numbers)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.AddResponse{Result: total})
}

func decodeAddRequest(w http.ResponseWriter, r *http.Request) (dto.AddRequest, error) {
	var req dto.AddRequest

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return dto.AddRequest{}, err
	}

	return req, nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrOutOfRange):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		slog.Error("add numbers failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("encode response failed", "error", err)
	}
}
