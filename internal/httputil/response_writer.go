package httputil

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
}

func WriteResponse(w http.ResponseWriter, code int, resp any) error {
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		return fmt.Errorf("encode response: %w", err)
	}

	return nil
}

func WriteMessage(w http.ResponseWriter, status int, message string) error {
	return WriteResponse(w, status, Response{Message: message})
}

func WriteError(w http.ResponseWriter, status int, err error) error {
	return WriteMessage(w, status, err.Error())
}
