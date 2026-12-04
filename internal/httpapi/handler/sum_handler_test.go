package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"adder/internal/apperrors"
)

type fakeAdder struct {
	total float64
	err   error
	got   []float64
}

func (f *fakeAdder) Add(_ context.Context, numbers []float64) (float64, error) {
	f.got = numbers
	return f.total, f.err
}

func TestSumHandlerAdd(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		adder      *fakeAdder
		wantStatus int
		wantBody   string
	}{
		{
			name:       "returns the total",
			body:       `{"numbers":[1,2,3]}`,
			adder:      &fakeAdder{total: 6},
			wantStatus: http.StatusOK,
			wantBody:   `{"result":6}`,
		},
		{
			name:       "rejects malformed JSON",
			body:       `{"numbers":`,
			adder:      &fakeAdder{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rejects unknown fields",
			body:       `{"nums":[1]}`,
			adder:      &fakeAdder{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "maps invalid input to 400",
			body:       `{"numbers":[]}`,
			adder:      &fakeAdder{err: fmt.Errorf("%w: at least one number is required", apperrors.ErrInvalidInput)},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid input: at least one number is required"}`,
		},
		{
			name:       "maps out of range to 422",
			body:       `{"numbers":[1]}`,
			adder:      &fakeAdder{err: apperrors.ErrOutOfRange},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "hides unexpected errors",
			body:       `{"numbers":[1]}`,
			adder:      &fakeAdder{err: errors.New("boom")},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error":"internal server error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			NewSumHandler(tt.adder).Add(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Fatalf("body = %s, want %s", rec.Body, tt.wantBody)
			}
		})
	}
}

func TestSumHandlerAddPassesNumbersToService(t *testing.T) {
	adder := &fakeAdder{}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(`{"numbers":[1.5,-2]}`))

	NewSumHandler(adder).Add(httptest.NewRecorder(), req)

	if len(adder.got) != 2 || adder.got[0] != 1.5 || adder.got[1] != -2 {
		t.Fatalf("service received %v, want [1.5 -2]", adder.got)
	}
}

type failingWriter struct {
	header http.Header
	status int
}

func (f *failingWriter) Header() http.Header       { return f.header }
func (f *failingWriter) WriteHeader(status int)    { f.status = status }
func (f *failingWriter) Write([]byte) (int, error) { return 0, errors.New("connection reset") }

func TestSumHandlerAddSurvivesWriteFailure(t *testing.T) {
	w := &failingWriter{header: http.Header{}}
	req := httptest.NewRequest(http.MethodPost, "/add", strings.NewReader(`{"numbers":[1]}`))

	NewSumHandler(&fakeAdder{total: 1}).Add(w, req)

	if w.status != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.status, http.StatusOK)
	}
}
