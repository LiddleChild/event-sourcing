package apperror

import "net/http"

var (
	ErrNotFound = Error{
		Code:    http.StatusNotFound,
		Message: "not found",
	}

	ErrInvalidInput = Error{
		Code:    http.StatusBadRequest,
		Message: "invalid input",
	}
)

type Error struct {
	Code    int
	Message string
}

func (err Error) Error() string {
	return err.Message
}
