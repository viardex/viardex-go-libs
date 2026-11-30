package response

import (
	"github.com/labstack/echo/v5"

	"github.com/viardex/viardex-go-libs/pagination"
)

type ApiResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

type ApiErrorDetail struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

type ApiErrorResponse struct {
	Success bool           `json:"success"`
	Error   ApiErrorDetail `json:"error"`
}

type PaginatedData[T any] struct {
	Items []T                       `json:"items"`
	Data  []T                       `json:"data"`
	Meta  pagination.PaginationMeta `json:"meta"`
}

func Success[T any](c *echo.Context, status int, message string, data T) error {
	return c.JSON(status, ApiResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *echo.Context, status int, code, message string) error {
	return c.JSON(status, ApiErrorResponse{
		Success: false,
		Error: ApiErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func Paginated[T any](message string, items []T, meta pagination.PaginationMeta) ApiResponse[PaginatedData[T]] {
	if items == nil {
		items = []T{}
	}
	return ApiResponse[PaginatedData[T]]{
		Success: true,
		Message: message,
		Data:    PaginatedData[T]{Items: items, Data: items, Meta: meta},
	}
}
