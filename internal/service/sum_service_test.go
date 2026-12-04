package service

import (
	"context"
	"errors"
	"math"
	"testing"

	"adder/internal/apperrors"
)

func TestSumServiceAdd(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		numbers []float64
		want    float64
		wantErr error
	}{
		{name: "adds numbers", ctx: context.Background(), numbers: []float64{1, 2, 3.5}, want: 6.5},
		{name: "rejects empty input", ctx: context.Background(), numbers: nil, wantErr: apperrors.ErrInvalidInput},
		{name: "reports overflow", ctx: context.Background(), numbers: []float64{math.MaxFloat64, math.MaxFloat64}, wantErr: apperrors.ErrOutOfRange},
		{name: "honours cancelled context", ctx: cancelled, numbers: []float64{1}, wantErr: context.Canceled},
	}

	svc := NewSumService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Add(tt.ctx, tt.numbers)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Add() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("Add() = %v, want %v", got, tt.want)
			}
		})
	}
}
