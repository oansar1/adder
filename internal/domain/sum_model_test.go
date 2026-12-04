package domain

import (
	"errors"
	"math"
	"testing"

	"adder/internal/apperrors"
)

func TestNewSum(t *testing.T) {
	tests := []struct {
		name     string
		operands []float64
		wantErr  error
	}{
		{name: "single number", operands: []float64{4}},
		{name: "several numbers", operands: []float64{1, 2, 3}},
		{name: "nil", operands: nil, wantErr: apperrors.ErrInvalidInput},
		{name: "empty", operands: []float64{}, wantErr: apperrors.ErrInvalidInput},
		{name: "NaN", operands: []float64{1, math.NaN()}, wantErr: apperrors.ErrInvalidInput},
		{name: "infinity", operands: []float64{math.Inf(-1)}, wantErr: apperrors.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSum(tt.operands)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSum(%v) error = %v, want %v", tt.operands, err, tt.wantErr)
			}
		})
	}
}

func TestNewSumCopiesOperands(t *testing.T) {
	operands := []float64{1, 2}
	sum, err := NewSum(operands)
	if err != nil {
		t.Fatalf("NewSum: %v", err)
	}

	operands[0] = 100

	got, err := sum.Total()
	if err != nil {
		t.Fatalf("Total: %v", err)
	}
	if got != 3 {
		t.Fatalf("Total() = %v after caller mutated input, want 3", got)
	}
}

func TestSumTotal(t *testing.T) {
	tests := []struct {
		name     string
		operands []float64
		want     float64
		wantErr  error
	}{
		{name: "single number", operands: []float64{4}, want: 4},
		{name: "integers", operands: []float64{1, 2, 3}, want: 6},
		{name: "negatives", operands: []float64{-5, 2}, want: -3},
		{name: "decimals", operands: []float64{0.5, 0.25}, want: 0.75},
		{name: "overflow", operands: []float64{math.MaxFloat64, math.MaxFloat64}, wantErr: apperrors.ErrOutOfRange},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sum, err := NewSum(tt.operands)
			if err != nil {
				t.Fatalf("NewSum: %v", err)
			}

			got, err := sum.Total()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Total() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("Total() = %v, want %v", got, tt.want)
			}
		})
	}
}
