package db

import (
	"fmt"
	"net/http"
)

// ErrorMiddleware wraps a normal handler and converts errors to corresponding http status codes
type ErrorMiddleware func(http.ResponseWriter, *http.Request) error

func (fn ErrorMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := fn(w, r)
	if err != nil {
		switch e := err.(type) {
		case *HTTPError:
			responseError(w, e)
		default:
			responseError(w, internalServerError(fmt.Errorf(""), err.Error()))
		}
	}
}

func responseError(w http.ResponseWriter, e *HTTPError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.StatusCode)
	_, err := w.Write([]byte(fmt.Sprintf(`{"message":%q}`, e.Message)))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
