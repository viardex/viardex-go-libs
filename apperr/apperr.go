// Package apperr defines structured HTTP/application error types and constructors.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

type Kind uint8

const (
	KindInternal Kind = iota
	KindBadRequest
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindUnprocessable
	KindLocked
	KindPreconditionRequired
	KindRateLimited
	KindNotImplemented
	KindBadGateway
	KindUnavailable
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Err     error
	base    error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *Error) Unwrap() []error {
	if e == nil {
		return nil
	}
	switch {
	case e.base != nil && e.Err != nil:
		return []error{e.base, e.Err}
	case e.base != nil:
		return []error{e.base}
	case e.Err != nil:
		return []error{e.Err}
	default:
		return nil
	}
}

func (e *Error) IsInternal() bool {
	return e == nil || e.Kind == KindInternal
}

func (e *Error) HTTPStatus() int {
	return e.StatusCode()
}

func (e *Error) StatusCode() int {
	if e == nil {
		return http.StatusInternalServerError
	}
	switch e.Kind {
	case KindBadRequest:
		return http.StatusBadRequest
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	case KindUnprocessable:
		return http.StatusUnprocessableEntity
	case KindLocked:
		return http.StatusLocked
	case KindPreconditionRequired:
		return http.StatusPreconditionRequired
	case KindRateLimited:
		return http.StatusTooManyRequests
	case KindNotImplemented:
		return http.StatusNotImplemented
	case KindBadGateway:
		return http.StatusBadGateway
	case KindUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func (e *Error) DefaultCode() string {
	if e == nil {
		return "INTERNAL_ERROR"
	}
	switch e.Kind {
	case KindBadRequest:
		return "BAD_REQUEST"
	case KindUnauthorized:
		return "UNAUTHORIZED"
	case KindForbidden:
		return "FORBIDDEN"
	case KindNotFound:
		return "NOT_FOUND"
	case KindConflict:
		return "CONFLICT"
	case KindUnprocessable:
		return "UNPROCESSABLE_ENTITY"
	case KindLocked:
		return "LOCKED"
	case KindPreconditionRequired:
		return "PRECONDITION_REQUIRED"
	case KindRateLimited:
		return "RATE_LIMITED"
	case KindNotImplemented:
		return "NOT_IMPLEMENTED"
	case KindBadGateway:
		return "BAD_GATEWAY"
	case KindUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_ERROR"
	}
}

func (e *Error) WithMessage(msg string) *Error {
	return &Error{
		Kind:    e.Kind,
		Code:    e.Code,
		Message: msg,
		Err:     e.Err,
		base:    e,
	}
}

func (e *Error) WithMessagef(format string, args ...any) *Error {
	return e.WithMessage(fmt.Sprintf(format, args...))
}

func (e *Error) WithCode(code string) *Error {
	return &Error{
		Kind:    e.Kind,
		Code:    code,
		Message: e.Message,
		Err:     e.Err,
		base:    e,
	}
}

func (e *Error) WithError(err error) *Error {
	return &Error{
		Kind:    e.Kind,
		Code:    e.Code,
		Message: e.Message,
		Err:     err,
		base:    e,
	}
}

func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

func Wrap(kind Kind, code, message string, err error) *Error {
	return &Error{Kind: kind, Code: code, Message: message, Err: err}
}

func BadRequest(code, message string) *Error { return New(KindBadRequest, code, message) }
func BadRequestf(code, f string, args ...any) *Error {
	return New(KindBadRequest, code, fmt.Sprintf(f, args...))
}
func Unauthorized(code, message string) *Error  { return New(KindUnauthorized, code, message) }
func Forbidden(code, message string) *Error     { return New(KindForbidden, code, message) }
func NotFound(code, message string) *Error      { return New(KindNotFound, code, message) }
func Conflict(code, message string) *Error      { return New(KindConflict, code, message) }
func Unprocessable(code, message string) *Error { return New(KindUnprocessable, code, message) }
func Locked(code, message string) *Error        { return New(KindLocked, code, message) }
func PreconditionRequired(code, message string) *Error {
	return New(KindPreconditionRequired, code, message)
}
func RateLimited(code, message string) *Error    { return New(KindRateLimited, code, message) }
func NotImplemented(code, message string) *Error { return New(KindNotImplemented, code, message) }
func BadGateway(code, message string) *Error     { return New(KindBadGateway, code, message) }
func Unavailable(code, message string) *Error    { return New(KindUnavailable, code, message) }
func Internal(code string, err error) *Error     { return Wrap(KindInternal, code, "", err) }

func IdempotencyKeyRequired() *Error {
	return BadRequest("IDEMPOTENCY_KEY_REQUIRED", "An idempotency key is required for this operation.")
}

func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
