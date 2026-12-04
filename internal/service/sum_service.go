// Package service orchestrates application use cases.
package service

import (
	"context"
	"fmt"

	"adder/internal/domain"
)

// SumService runs the "add numbers" use case.
type SumService struct{}

// NewSumService creates a SumService.
func NewSumService() *SumService {
	return &SumService{}
}

// Add builds a Sum from the given numbers and returns its total.
func (s *SumService) Add(ctx context.Context, numbers []float64) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("add numbers: %w", err)
	}

	sum, err := domain.NewSum(numbers)
	if err != nil {
		return 0, fmt.Errorf("add numbers: %w", err)
	}

	total, err := sum.Total()
	if err != nil {
		return 0, fmt.Errorf("add numbers: %w", err)
	}

	return total, nil
}
