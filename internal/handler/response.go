package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/apperr"
)

// ErrorBody is the single error format used by every endpoint:
//
//	{"error": {"code": "VALIDATION_FAILED", "message": "...", "fields": {...}}}
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func statusFor(k apperr.Kind) int {
	switch k {
	case apperr.KindValidation:
		return http.StatusBadRequest
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// writeError maps every domain error to an HTTP status in one place.
// Internal details (SQL, stack traces) are logged, never returned.
func writeError(c *gin.Context, err error) {
	e, ok := apperr.As(err)
	if !ok {
		e = apperr.Internal(err)
	}
	status := statusFor(e.Kind)
	if status == http.StatusInternalServerError {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		e = apperr.Internal(nil)
	}
	c.AbortWithStatusJSON(status, ErrorBody{Error: ErrorDetail{Code: e.Code, Message: e.Message, Fields: e.Fields}})
}

func badRequest(c *gin.Context, code, message string, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: ErrorDetail{Code: code, Message: message, Fields: fields}})
}
