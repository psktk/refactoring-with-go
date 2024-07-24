package db

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestError(t *testing.T) {
	e := NewHTTPError(assert.AnError, http.StatusInternalServerError, "some message")
	assert.NotEmpty(t, e.Error())
}

func TestNotFound(t *testing.T) {
	e := notFound(assert.AnError, "some message")
	assert.Equal(t, http.StatusNotFound, e.StatusCode)
	assert.Equal(t, assert.AnError, e.Err)
	assert.Equal(t, "some message", e.Message)
}

func TestBadRequest(t *testing.T) {
	e := badRequest(assert.AnError, "some message")
	assert.Equal(t, http.StatusBadRequest, e.StatusCode)
	assert.Equal(t, assert.AnError, e.Err)
	assert.Equal(t, "some message", e.Message)
}

func TestInternalServerError(t *testing.T) {
	e := internalServerError(assert.AnError, "some message")
	assert.Equal(t, http.StatusInternalServerError, e.StatusCode)
	assert.Equal(t, assert.AnError, e.Err)
	assert.Equal(t, "some message", e.Message)
}
