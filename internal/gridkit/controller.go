package gridkit

import (
	"errors"
	"strconv"

	"github.com/gomnium/gomnium/auth/rbac"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models/ent"
)

func RecordID(c *gc.Context) (int, error) {
	value := c.Request.PathValue("id")
	id, err := strconv.Atoi(value)
	if err != nil || id < 1 {
		return 0, &gc.HTTPError{Status: 400, Code: "invalid_id"}
	}
	return id, nil
}

func DetailError(err error) error {
	if errors.Is(err, rbac.ErrUnauthenticated) {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	if errors.Is(err, rbac.ErrDenied) || errors.Is(err, grid.ErrDenied) {
		return &gc.HTTPError{Status: 403, Code: "forbidden"}
	}
	var required *grid.RequiredFieldError
	if errors.As(err, &required) || errors.Is(err, grid.ErrInput) || errors.Is(err, grid.ErrAssignment) {
		return grid.HTTPError(err)
	}
	if errors.Is(err, ErrValidation) || ent.IsValidationError(err) {
		return &gc.HTTPError{Status: 422, Code: "invalid_fields"}
	}
	if errors.Is(err, ErrRelation) {
		return &gc.HTTPError{Status: 422, Code: "invalid_relation"}
	}
	// Ent constraint errors unwrap their driver error. Inspect SQLSTATE before
	// the generic constraint category; never parse or return database messages.
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		switch state.SQLState() {
		case "40001":
			return &gc.HTTPError{Status: 409, Code: "serialization_conflict"}
		case "40P01":
			return &gc.HTTPError{Status: 409, Code: "deadlock_conflict"}
		case "23505":
			return &gc.HTTPError{Status: 409, Code: "unique_conflict"}
		case "23503":
			return &gc.HTTPError{Status: 422, Code: "invalid_relation"}
		}
	}
	if ent.IsConstraintError(err) {
		return &gc.HTTPError{Status: 409, Code: "conflict"}
	}
	if errors.Is(err, orm.ErrNotFound) {
		return &gc.HTTPError{Status: 404, Code: "not_found"}
	}
	return err // Controller renders a generic 500; private SQL errors stay private.
}

var (
	ErrValidation = errors.New("invalid employee fields")
	ErrRelation   = errors.New("invalid employee relation")
)
