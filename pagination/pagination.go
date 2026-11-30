// Package pagination provides page/limit normalization, bounds checks, and pagination response metadata.
package pagination

import (
	"math"
	"strconv"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Params struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func ParseValues(pageValue, limitValue string) Params {
	page := DefaultPage
	limit := DefaultPageSize
	if parsed, err := strconv.Atoi(pageValue); err == nil && parsed > 0 {
		page = parsed
	}
	if parsed, err := strconv.Atoi(limitValue); err == nil && parsed > 0 {
		limit = parsed
	}
	return Normalize(page, limit)
}

func safeOffset(page, limit int) int {
	if page <= 1 || limit <= 0 {
		return 0
	}
	pMinus := page - 1
	if pMinus > math.MaxInt32/limit {
		return math.MaxInt32
	}
	return pMinus * limit
}

func ParseValuesWithBounds(pageValue, limitValue string, defaultLimit, maxLimit int) Params {
	if defaultLimit < 1 {
		defaultLimit = DefaultPageSize
	}
	if maxLimit < defaultLimit {
		maxLimit = MaxPageSize
	}
	page := DefaultPage
	limit := defaultLimit
	if parsed, err := strconv.Atoi(pageValue); err == nil && parsed > 0 {
		page = parsed
	}
	if parsed, err := strconv.Atoi(limitValue); err == nil && parsed > 0 {
		limit = parsed
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return Params{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func Normalize(page, limit int) Params {
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultPageSize
	} else if limit > MaxPageSize {
		limit = MaxPageSize
	}

	return Params{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func NormalizeWithBounds(page, limit, defaultLimit, maxLimit int) Params {
	if defaultLimit < 1 {
		defaultLimit = DefaultPageSize
	}
	if maxLimit < defaultLimit {
		maxLimit = MaxPageSize
	}
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 || limit > maxLimit {
		limit = defaultLimit
	}
	return Params{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func PageLimitOffset32(page, limit, defaultLimit, maxLimit int) (int32, int32) {
	p := NormalizeWithBounds(page, limit, defaultLimit, maxLimit)
	if p.Offset > math.MaxInt32 {
		return int32(p.Limit), math.MaxInt32
	}
	return int32(p.Limit), int32(p.Offset)
}

// SliceBounds computes safe half-open [start, end) indices for in-memory pagination.
func SliceBounds(total, page, limit, defaultLimit, maxLimit int) (start, end int) {
	if total <= 0 {
		return 0, 0
	}
	p := NormalizeWithBounds(page, limit, defaultLimit, maxLimit)
	if p.Limit <= 0 || p.Page-1 > total/p.Limit {
		return total, total
	}
	start = (p.Page - 1) * p.Limit
	if start >= total {
		return total, total
	}
	if p.Limit > total-start {
		return start, total
	}
	return start, start + p.Limit
}

type Meta struct {
	CurrentPage     int   `json:"currentPage"`
	TotalPages      int   `json:"totalPages"`
	TotalItems      int64 `json:"totalItems"`
	ItemsPerPage    int   `json:"itemsPerPage"`
	HasNextPage     bool  `json:"hasNextPage"`
	HasPreviousPage bool  `json:"hasPreviousPage"`
	Page            int   `json:"page"`
	Limit           int   `json:"limit"`
	Total           int64 `json:"total"`
}

func BuildMeta(total int64, params Params) Meta {
	totalPages := 0
	if params.Limit > 0 && total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(params.Limit)))
	}
	if totalPages == 0 && total > 0 {
		totalPages = 1
	}

	return Meta{
		CurrentPage:     params.Page,
		TotalPages:      totalPages,
		TotalItems:      total,
		ItemsPerPage:    params.Limit,
		HasNextPage:     params.Page < totalPages,
		HasPreviousPage: params.Page > 1,
		Page:            params.Page,
		Limit:           params.Limit,
		Total:           total,
	}
}

type Result[T any] struct {
	Items []T  `json:"items"`
	Meta  Meta `json:"meta"`
}
