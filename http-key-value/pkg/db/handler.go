package db

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/anuchito/httpkeyvaluedb/pb"
	"github.com/anuchito/httpkeyvaluedb/pkg/version"
)

type database interface {
	Delete(key string) error
	Get(key string) (*pb.Entity, error)
	Set(entity *pb.Entity) error
}

// NewMainHandler creates all http handlers
func NewMainHandler(h *Handler) http.Handler {
	r := http.NewServeMux()
	r.Handle("/db/", ErrorMiddleware(h.HandleDb))
	r.HandleFunc("/healthz", okHandler)
	r.HandleFunc("/readyz", okHandler)
	r.Handle("/version", ErrorMiddleware(versionHandler))
	return r
}

func okHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func versionHandler(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write([]byte(
		fmt.Sprintf(`{"buildTime":%q, "commit":%q, "release":%q}`, version.BuildTime, version.Commit, version.Release),
	))
	if err != nil {
		return fmt.Errorf("Error writing to http response: %v", err)
	}
	return nil
}

// Handler holds all http methods
type Handler struct {
	db database
}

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

func notFound(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusNotFound, message)
}

func badRequest(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusBadRequest, message)
}

func internalServerError(err error, message string) *HTTPError {
	return NewHTTPError(err, http.StatusInternalServerError, message)
}

// ErrorMiddleware wraps a normal handler and converts errors to corresponding http status codes
type ErrorMiddleware func(http.ResponseWriter, *http.Request) error

func (fn ErrorMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := fn(w, r)
	if err != nil {
		switch e := err.(type) {
		case *HTTPError:
			responseError(w, e.StatusCode, e.Error())
		default:
			err := internalServerError(fmt.Errorf(""), err.Error())
			responseError(w, err.StatusCode, err.Message)
		}
	}
}

func responseError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, err := w.Write([]byte(fmt.Sprintf(`{"message":%q}`, message)))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// NewHandler is a constructor of all handlers
func NewHandler(db database) *Handler {
	return &Handler{db: db}
}

func getID(s string) (string, error) {
	id := strings.TrimPrefix(s, "/db/")
	arr := strings.Split(id, "/")
	if len(arr) != 1 {
		return "", fmt.Errorf("id contains a slash /, %s", id)
	}
	return id, nil
}

// HandleDb handles all http routes
func (h *Handler) HandleDb(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodGet:
		return h.getHandler(w, r)
	case http.MethodPost:
		return h.setHandler(w, r)
	case http.MethodDelete:
		return h.deleteHandler(w, r)
	default:
		return notFound(fmt.Errorf(""), "NOT FOUND")
	}
}

func (h *Handler) setHandler(w http.ResponseWriter, r *http.Request) error {
	key, err := getID(r.URL.Path)
	if err != nil {
		return badRequest(err, "requested key not valid")
	}

	if r.Header.Get("Content-Type") != "application/octet-stream" {
		return badRequest(fmt.Errorf(""), "Mime-Type not supported, application/octet-stream is supported")
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	entity := &pb.Entity{Key: key, Value: body}
	err = h.db.Set(entity)
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusCreated)
	return nil
}

func (h *Handler) getHandler(w http.ResponseWriter, r *http.Request) error {
	key, err := getID(r.URL.Path)
	if err != nil {
		return badRequest(err, "requested key not valid")
	}
	entity, err := h.db.Get(key)
	if err != nil {
		return internalServerError(err, "error GET the requested key")
	}
	if entity == nil {
		return notFound(fmt.Errorf(""), "key does not exist")
	}

	if r.URL.Query().Get("format") == "json" {
		w.Header().Set("Content-Type", "application/json")
	}
	fmt.Fprintf(w, "%s", entity.Value)
	return nil
}

func (h *Handler) deleteHandler(w http.ResponseWriter, r *http.Request) error {
	key, err := getID(r.URL.Path)
	if err != nil {
		return badRequest(err, "requested key not valid")
	}
	err = h.db.Delete(key)
	if err != nil {
		return badRequest(err, "requested key does not exist")
	}
	w.WriteHeader(http.StatusOK)
	return nil
}
