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

type PaginationParams struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func ParsePaginationValues(pageValue, limitValue string) PaginationParams {
	page := DefaultPage
	limit := DefaultPageSize
	if parsed, err := strconv.Atoi(pageValue); err == nil && parsed > 0 {
		page = parsed
	}
	if parsed, err := strconv.Atoi(limitValue); err == nil && parsed > 0 {
		limit = parsed
	}
	return NormalizePagination(page, limit)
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

func ParsePaginationValuesWithBounds(pageValue, limitValue string, defaultLimit, maxLimit int) PaginationParams {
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
	return PaginationParams{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func NormalizePagination(page, limit int) PaginationParams {
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultPageSize
	} else if limit > MaxPageSize {
		limit = MaxPageSize
	}

	return PaginationParams{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func NormalizePaginationWithBounds(page, limit, defaultLimit, maxLimit int) PaginationParams {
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
	return PaginationParams{
		Page:   page,
		Limit:  limit,
		Offset: safeOffset(page, limit),
	}
}

func PageLimitOffset32(page, limit, defaultLimit, maxLimit int) (int32, int32) {
	p := NormalizePaginationWithBounds(page, limit, defaultLimit, maxLimit)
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
	p := NormalizePaginationWithBounds(page, limit, defaultLimit, maxLimit)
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

type PaginationMeta struct {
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

func BuildPaginationMeta(total int64, params PaginationParams) PaginationMeta {
	totalPages := 0
	if params.Limit > 0 && total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(params.Limit)))
	}
	if totalPages == 0 && total > 0 {
		totalPages = 1
	}

	return PaginationMeta{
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

type PaginatedResult[T any] struct {
	Items []T            `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}
