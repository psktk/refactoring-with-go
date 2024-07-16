package db

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSingleHttpDelete(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(testdb)
	srv := httptest.NewServer(r)

	// act
	value := []byte("bar")
	resp, err := http.Post(fmt.Sprintf("%s/db/foo", srv.URL), "application/octet-stream", bytes.NewReader(value))
	if err != nil {
		t.Fatalf("error http SET %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("statusCode expected %d, got %d", http.StatusCreated, resp.StatusCode)
	}
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/db/foo", srv.URL), nil)
	if err != nil {
		t.Fatalf("error creating DELETE request %v", err)
	}
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("error DELETE %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}
	resp, err = http.Get(fmt.Sprintf("%s/db/foo", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}
}

func TestSingleHttpSetAndGet(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(testdb)
	srv := httptest.NewServer(r)

	// act
	value := []byte("bar")
	resp, err := http.Post(fmt.Sprintf("%s/db/foo", srv.URL), "application/octet-stream", bytes.NewReader(value))
	if err != nil {
		t.Fatalf("error http SET %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("statusCode expected %d, got %d", http.StatusCreated, resp.StatusCode)
	}
	resp, err = http.Get(fmt.Sprintf("%s/db/foo", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}
	body, err := ioutil.ReadAll(resp.Body)
	defer resp.Body.Close()
	if string(body) != string(value) {
		t.Fatalf("body expected %s, got %s", value, body)
	}
}

func TestHealthAndReady(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(testdb)
	srv := httptest.NewServer(r)

	// act
	resp, err := http.Get(fmt.Sprintf("%s/healthz", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	resp, err = http.Get(fmt.Sprintf("%s/readyz", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestVersionHandler(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(testdb)
	srv := httptest.NewServer(r)

	// act
	resp, err := http.Get(fmt.Sprintf("%s/version", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()

	assert.NoError(t, err)
	assert.Equal(t, `{"buildTime":"unset","commit":"unset","release":"unset"}`, string(body))
}

func TestBadRequest(t *testing.T) {
	err := BadRequest(assert.AnError, "some message")

	e, ok := err.(*HTTPError)
	assert.True(t, ok)
	assert.Equal(t, assert.AnError, e.Err)
	assert.Equal(t, http.StatusBadRequest, e.StatusCode)
	assert.Equal(t, "some message", e.Message)
}

func TestNotFound(t *testing.T) {
	err := NotFound("NOT FOUND")

	e, ok := err.(*HTTPError)
	assert.True(t, ok)
	assert.Equal(t, "", e.Err.Error())
	assert.Equal(t, http.StatusNotFound, e.StatusCode)
	assert.Equal(t, "NOT FOUND", e.Message)
}

func TestInternalServerError(t *testing.T) {
	err := InternalServerError(assert.AnError, "some error")

	e, ok := err.(*HTTPError)
	assert.True(t, ok)
	assert.Equal(t, assert.AnError, e.Err)
	assert.Equal(t, http.StatusInternalServerError, e.StatusCode)
	assert.Equal(t, "some error", e.Message)
}
