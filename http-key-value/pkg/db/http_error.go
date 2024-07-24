package db

import (
	"fmt"
	"net/http"
)

// HTTPError contains http status code
type HTTPError struct {
	Err        error
	StatusCode int
	Message    string
}

// NewHTTPError constructor
func NewHTTPError(err error, statusCode int, message string) *HTTPError {
	return &HTTPError{Err: err, StatusCode: statusCode, Message: message}
}

func (e *HTTPError) Error() string {
	// only log detailed error, don't return it to client
	fmt.Printf(e.Err.Error() + ": " + e.Message + "\n")
	return e.Message
}

func (e *HTTPError) response(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.StatusCode)
	_, err := w.Write([]byte(fmt.Sprintf(`{"message":%q}`, e.Message)))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func notFound(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusNotFound, message)
}

func badRequest(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusBadRequest, message)
}

func internalServerError(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusInternalServerError, message)
}
