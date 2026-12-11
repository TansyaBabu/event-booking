package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"event-booking/internal/model"
)

// bindJSON decodes the body into dst and validates its binding tags. On
// failure it writes a 400 with a precise reason and returns false.
func bindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var verrs validator.ValidationErrors
	switch {
	case errors.Is(err, io.EOF):
		badRequest(c, "EMPTY_BODY", "request body is empty; send a JSON object", nil)
	case errors.As(err, &syntaxErr):
		badRequest(c, "MALFORMED_JSON", fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset), nil)
	case errors.Is(err, io.ErrUnexpectedEOF):
		badRequest(c, "MALFORMED_JSON", "malformed JSON: unexpected end of input", nil)
	case errors.As(err, &typeErr):
		field := typeErr.Field
		if field == "" {
			badRequest(c, "INVALID_TYPE", "request body must be a JSON object", nil)
			return false
		}
		msg := fmt.Sprintf("%s must be of type %s, got %s", field, jsonType(typeErr.Type.Kind().String()), typeErr.Value)
		badRequest(c, "INVALID_TYPE", msg, map[string]string{field: msg})
	case errors.As(err, &verrs):
		fields := make(map[string]string, len(verrs))
		for _, fe := range verrs {
			fields[fe.Field()] = validationMessage(fe)
		}
		badRequest(c, "VALIDATION_FAILED", "one or more fields are invalid", fields)
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		badRequest(c, "UNKNOWN_FIELD", strings.TrimPrefix(err.Error(), "json: "), nil)
	default:
		badRequest(c, "MALFORMED_JSON", "request body is not valid JSON", nil)
	}
	return false
}

func jsonType(goKind string) string {
	switch {
	case strings.HasPrefix(goKind, "int"), strings.HasPrefix(goKind, "uint"), strings.HasPrefix(goKind, "float"):
		return "number"
	case goKind == "bool":
		return "boolean"
	case goKind == "string":
		return "string"
	}
	return goKind
}

func validationMessage(fe validator.FieldError) string {
	f := fe.Field()
	switch fe.Tag() {
	case "required":
		return f + " is required"
	case "email":
		return f + " must be a valid email address"
	case "gt":
		return f + " must be greater than " + fe.Param()
	case "gte":
		return f + " must be at least " + fe.Param()
	case "max":
		return f + " must be at most " + fe.Param() + " characters"
	case "oneof":
		return f + " must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "e164orlocal":
		return f + " must contain 10 to 15 digits, optionally starting with +"
	}
	return f + " is invalid (" + fe.Tag() + ")"
}

// pathID reads a positive integer path parameter.
func pathID(c *gin.Context, name string) (int, bool) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil || id <= 0 {
		badRequest(c, "INVALID_ID", fmt.Sprintf("%s must be a positive integer", name), nil)
		return 0, false
	}
	return id, true
}

// queryInt reads an optional non-negative integer query parameter.
func queryInt(c *gin.Context, name string, errs map[string]string) int {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		errs[name] = name + " must be a positive integer"
		return 0
	}
	return n
}

func queryDate(c *gin.Context, name string, errs map[string]string) *time.Time {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil
	}
	t, err := time.Parse(model.DateLayout, raw)
	if err != nil {
		errs[name] = name + " must be a date in YYYY-MM-DD format"
		return nil
	}
	return &t
}

func queryBool(c *gin.Context, name string, errs map[string]string) bool {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return false
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		errs[name] = name + " must be true or false"
	}
	return b
}

// pagination reads ?page=&limit=; invalid values are reported in errs.
func pagination(c *gin.Context, errs map[string]string) model.Pagination {
	p := model.Pagination{Page: queryInt(c, "page", errs), Limit: queryInt(c, "limit", errs)}
	if p.Limit > model.MaxLimit {
		errs["limit"] = fmt.Sprintf("limit must be at most %d", model.MaxLimit)
	}
	return p
}

// queryErrors writes a 400 if any query parameter was invalid.
func queryErrors(c *gin.Context, errs map[string]string) bool {
	if len(errs) == 0 {
		return false
	}
	badRequest(c, "INVALID_QUERY", "one or more query parameters are invalid", errs)
	return true
}
