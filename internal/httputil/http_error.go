package httputil

import (
	"errors"
	"net/http"

	"github.com/LiddleChild/event-soucing/internal/apperror"
)

type HandlerError func(http.ResponseWriter, *http.Request) error

func WrapHandler(handler HandlerError) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			code := http.StatusInternalServerError
			if appErr, ok := errors.AsType[apperror.Error](err); ok {
				code = appErr.Code
			}

			_ = WriteError(w, code, err)
		}
	})
}
