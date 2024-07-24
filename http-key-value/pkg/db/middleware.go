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
			e.response(w)
		default:
			internalServerError(fmt.Errorf(""), err.Error()).response(w)
		}
	}
}
