// Package domain contains the business model for adding numbers.
package domain

import (
	"fmt"
	"math"

	"adder/internal/apperrors"
)

// Sum is a validated collection of numbers to add together.
type Sum struct {
	operands []float64
}

// NewSum builds a Sum, rejecting an empty or non-finite set of operands.
func NewSum(operands []float64) (Sum, error) {
	if len(operands) == 0 {
		return Sum{}, fmt.Errorf("%w: at least one number is required", apperrors.ErrInvalidInput)
	}

	for i, n := range operands {
		if !isFinite(n) {
			return Sum{}, fmt.Errorf("%w: number at index %d is not finite", apperrors.ErrInvalidInput, i)
		}
	}

	copied := make([]float64, len(operands))
	copy(copied, operands)

	return Sum{operands: copied}, nil
}

// Total adds the operands, failing if the result overflows to infinity.
func (s Sum) Total() (float64, error) {
	var total float64
	for _, n := range s.operands {
		total += n
	}

	if !isFinite(total) {
		return 0, fmt.Errorf("%w: sum exceeds the representable range", apperrors.ErrOutOfRange)
	}

	return total, nil
}

func isFinite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}
