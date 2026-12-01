package listing

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	MaxPageSize = 100
	MaxQueryLen = 100
	DefaultPage = 1
	DefaultSize = 10
)

// ValidationError is a domain validation failure identifiable via errors.As.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

func validation(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// ValidateParams checks SearchParams and normalizes City/Keyword (trim).
// Safe to call from HTTP and from direct domain use.
func ValidateParams(p *SearchParams) error {
	if !isFinite(p.TargetBudget) || p.TargetBudget <= 0 {
		return validation("targetBudget", "must be a finite number greater than 0")
	}
	if p.MinPrice != nil {
		if !isFinite(*p.MinPrice) || *p.MinPrice < 0 {
			return validation("minPrice", "must be a finite number >= 0")
		}
	}
	if p.MaxPrice != nil {
		if !isFinite(*p.MaxPrice) || *p.MaxPrice < 0 {
			return validation("maxPrice", "must be a finite number >= 0")
		}
	}
	if p.MinPrice != nil && p.MaxPrice != nil && *p.MinPrice > *p.MaxPrice {
		return validation("minPrice", "cannot be greater than maxPrice")
	}
	if p.MinBedrooms != nil && *p.MinBedrooms < 0 {
		return validation("minBedrooms", "must be an integer >= 0")
	}
	if p.Page < 1 {
		return validation("page", "must be an integer >= 1")
	}
	if p.PageSize < 1 || p.PageSize > MaxPageSize {
		return validation("pageSize", fmt.Sprintf("must be an integer between 1 and %d", MaxPageSize))
	}
	if utf8.RuneCountInString(p.City) > MaxQueryLen {
		return validation("city", "exceeds maximum length")
	}
	if utf8.RuneCountInString(p.Keyword) > MaxQueryLen {
		return validation("keyword", "exceeds maximum length")
	}

	p.City = strings.TrimSpace(p.City)
	p.Keyword = strings.TrimSpace(p.Keyword)
	return nil
}
