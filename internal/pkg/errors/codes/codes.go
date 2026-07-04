package codes

import "net/http"

// Code is an application-level status code, decoupled from HTTP so the same
// error can be reused by a future gRPC/CLI delivery layer.
type Code string

const (
	SUCCESS              Code = "SUCCESS"
	INVALID_INPUT        Code = "INVALID_INPUT"
	NOT_FOUND            Code = "NOT_FOUND"
	CONFLICT             Code = "CONFLICT"
	UNPROCESSABLE_ENTITY Code = "UNPROCESSABLE_ENTITY"
	PERMISSION_DENIED    Code = "PERMISSION_DENIED"
	FORBIDDEN            Code = "FORBIDDEN"
	INTERNAL             Code = "INTERNAL"
	UNKNOWN              Code = "UNKNOWN"
)

// HttpStatus maps a Code to the HTTP status the delivery/http layer should
// respond with. Keeping this mapping here (not in the delivery layer) means
// any delivery adapter gets the same status for the same error for free.
func (c Code) HttpStatus() int {
	switch c {
	case SUCCESS:
		return http.StatusOK
	case INVALID_INPUT:
		return http.StatusBadRequest
	case NOT_FOUND:
		return http.StatusNotFound
	case CONFLICT:
		return http.StatusConflict
	case UNPROCESSABLE_ENTITY:
		return http.StatusUnprocessableEntity
	case PERMISSION_DENIED:
		return http.StatusUnauthorized
	case FORBIDDEN:
		return http.StatusForbidden
	case INTERNAL:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
