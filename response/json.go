// Package response renders consistent JSON success, error, and paginated Echo API responses.
package response

import (
	"github.com/labstack/echo/v5"

	"github.com/viardex/viardex-go-libs/pagination"
)

type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

type APIErrorDetail struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

type APIErrorResponse struct {
	Success bool           `json:"success"`
	Error   APIErrorDetail `json:"error"`
}

type PaginatedData[T any] struct {
	Items []T             `json:"items"`
	Data  []T             `json:"data"`
	Meta  pagination.Meta `json:"meta"`
}

func Success[T any](c *echo.Context, status int, message string, data T) error {
	return c.JSON(status, APIResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *echo.Context, status int, code, message string) error {
	return c.JSON(status, APIErrorResponse{
		Success: false,
		Error: APIErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func Paginated[T any](message string, items []T, meta pagination.Meta) APIResponse[PaginatedData[T]] {
	if items == nil {
		items = []T{}
	}
	return APIResponse[PaginatedData[T]]{
		Success: true,
		Message: message,
		Data:    PaginatedData[T]{Items: items, Data: items, Meta: meta},
	}
}
