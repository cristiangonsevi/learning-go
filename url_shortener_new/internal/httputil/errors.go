package httputil

import (
	"errors"
	"log"
	"net/http"
)

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) UnWrap() error {
	return e.Err
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		WriteJSON(w, appErr.Code, map[string]string{"error": appErr.Message})
		return
	}
	log.Println("Error in request ", err)
	WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}
