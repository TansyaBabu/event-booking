// Package apperr defines the domain errors shared by all layers. The
// repository and service return these; the handler maps them to HTTP
// status codes in one place (handler.writeError).
package apperr

import (
	"errors"
	"fmt"
)

type Kind int

const (
	KindInternal   Kind = iota // 500
	KindValidation             // 400
	KindNotFound               // 404
	KindConflict               // 409
)

// Error is the single error type used across the application.
type Error struct {
	Kind    Kind
	Code    string            // machine-readable, e.g. VALIDATION_FAILED
	Message string            // human-readable
	Fields  map[string]string // per-field validation messages
	Err     error             // wrapped cause (never shown to clients)
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// As extracts an *Error from any wrapped error.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// IsKind reports whether err is an *Error of the given kind.
func IsKind(err error, k Kind) bool {
	e, ok := As(err)
	return ok && e.Kind == k
}

// Code returns the machine-readable code of err, or "" if it is not an *Error.
func Code(err error) string {
	if e, ok := As(err); ok {
		return e.Code
	}
	return ""
}

func Validation(message string, fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Code: "VALIDATION_FAILED", Message: message, Fields: fields}
}

func FieldError(field, message string) *Error {
	return Validation(message, map[string]string{field: message})
}

func InvalidReference(field, message string) *Error {
	return &Error{Kind: KindValidation, Code: "INVALID_REFERENCE", Message: message,
		Fields: map[string]string{field: message}}
}

func NotFound(resource string, id int) *Error {
	return &Error{Kind: KindNotFound, Code: "NOT_FOUND",
		Message: fmt.Sprintf("%s with id %d not found", resource, id)}
}

func Conflict(code, message string) *Error {
	return &Error{Kind: KindConflict, Code: code, Message: message}
}

// BusinessRule is a 400 for well-formed input that breaks a business rule,
// e.g. more tickets than the venue holds. The code says which rule.
func BusinessRule(code, message string) *Error {
	return &Error{Kind: KindValidation, Code: code, Message: message}
}

func Internal(err error) *Error {
	return &Error{Kind: KindInternal, Code: "INTERNAL_ERROR", Message: "an unexpected error occurred", Err: err}
}
