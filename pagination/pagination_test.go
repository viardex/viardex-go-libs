package pagination_test

import (
	"math"
	"testing"

	"github.com/viardex/viardex-go-libs/pagination"
)

func TestPagination_Normalize(t *testing.T) {
	t.Parallel()
	p := pagination.NormalizePagination(0, 0)
	if p.Page != 1 || p.Limit != 20 || p.Offset != 0 {
		t.Fatalf("unexpected defaults: %+v", p)
	}

	p2 := pagination.NormalizePagination(3, 50)
	if p2.Page != 3 || p2.Limit != 50 || p2.Offset != 100 {
		t.Fatalf("unexpected calculation: %+v", p2)
	}

	p3 := pagination.NormalizePagination(1, 500)
	if p3.Limit != pagination.MaxPageSize {
		t.Fatalf("expected cap at MaxPageSize, got %d", p3.Limit)
	}
}

func TestPagination_Parse(t *testing.T) {
	t.Parallel()
	p := pagination.ParsePaginationValues("2", "15")
	if p.Page != 2 || p.Limit != 15 || p.Offset != 15 {
		t.Fatalf("unexpected parsed values: %+v", p)
	}
}

func TestPagination_BuildMeta(t *testing.T) {
	t.Parallel()
	params := pagination.PaginationParams{Page: 2, Limit: 10, Offset: 10}
	meta := pagination.BuildPaginationMeta(45, params)
	if meta.CurrentPage != 2 || meta.TotalPages != 5 || meta.TotalItems != 45 {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if !meta.HasNextPage || !meta.HasPreviousPage {
		t.Fatalf("expected hasNext and hasPrev to be true")
	}
}

func TestPagination_PageLimitOffset32(t *testing.T) {
	t.Parallel()
	limit, offset := pagination.PageLimitOffset32(0, 500, 20, 100)
	if limit != 20 || offset != 0 {
		t.Fatalf("expected (20, 0), got (%d, %d)", limit, offset)
	}

	limit, offset = pagination.PageLimitOffset32(3, 50, 20, 100)
	if limit != 50 || offset != 100 {
		t.Fatalf("expected (50, 100), got (%d, %d)", limit, offset)
	}

	limit, offset = pagination.PageLimitOffset32(math.MaxInt32, 100, 20, 100)
	if limit != 100 || offset != math.MaxInt32 {
		t.Fatalf("expected clamped offset math.MaxInt32 without wrap, got (%d, %d)", limit, offset)
	}

	p := pagination.NormalizePagination(math.MaxInt, 100)
	if p.Offset != math.MaxInt32 || int32(p.Offset) != math.MaxInt32 {
		t.Fatalf("expected NormalizePagination offset clamped to math.MaxInt32, got %d (int32=%d)", p.Offset, int32(p.Offset))
	}
}

func TestPagination_SliceBoundsLargePage(t *testing.T) {
	t.Parallel()
	start, end := pagination.SliceBounds(5, math.MaxInt32, 20, 20, 100)
	if start != 5 || end != 5 {
		t.Fatalf("expected (5, 5) for out-of-range page, got (%d, %d)", start, end)
	}
	start, end = pagination.SliceBounds(5, 2, 3, 20, 100)
	if start != 3 || end != 5 {
		t.Fatalf("expected (3, 5), got (%d, %d)", start, end)
	}
}
