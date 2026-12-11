package entrepo

import (
	"errors"
	"fmt"

	"github.com/lib/pq"

	"event-booking/ent"
	"event-booking/internal/apperr"
)

// mapErr turns Ent / PostgreSQL errors into domain errors so that no
// database detail ever reaches the handler or the client.
func mapErr(err error, resource string, id int) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.As(err); ok {
		return err
	}
	switch {
	case ent.IsNotFound(err):
		return apperr.NotFound(resource, id)
	case ent.IsValidationError(err):
		return apperr.Validation(fmt.Sprintf("invalid %s: %v", resource, err), nil)
	case ent.IsConstraintError(err):
		return constraintErr(err)
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return constraintErr(err)
	}
	return apperr.Internal(err)
}

func constraintErr(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return apperr.Conflict("CONSTRAINT_VIOLATION", "the request violates a database constraint")
	}
	switch pqErr.Code {
	case "23505": // unique_violation
		return apperr.Conflict("DUPLICATE", fmt.Sprintf("a record with the same value already exists (%s)", pqErr.Constraint))
	case "23503": // foreign_key_violation
		return apperr.Conflict("REFERENCE_VIOLATION", "the record is referenced by, or references, a missing record")
	case "23514": // check_violation
		return apperr.Conflict("CHECK_VIOLATION", fmt.Sprintf("the change breaks rule %s", pqErr.Constraint))
	case "40001", "40P01": // serialization_failure, deadlock_detected
		return apperr.Conflict("CONCURRENT_UPDATE", "the record was changed by another request, please retry")
	}
	return apperr.Internal(err)
}
