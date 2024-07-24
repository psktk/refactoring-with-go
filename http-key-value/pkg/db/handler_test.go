package db

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSingleHttpDelete(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(NewHandler(NewDB(NewFile(testdb))))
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
	r := NewMainHandler(NewHandler(NewDB(NewFile(testdb))))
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
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("error io.ReadAll: %v", err)
	}
	defer resp.Body.Close()
	if string(body) != string(value) {
		t.Fatalf("body expected %s, got %s", value, body)
	}
}

func TestHealthAndReady(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(NewHandler(NewDB(NewFile(testdb))))
	srv := httptest.NewServer(r)

	// act
	resp, err := http.Get(fmt.Sprintf("%s/healthz", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}

	resp, err = http.Get(fmt.Sprintf("%s/readyz", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}
}

func TestVersionHandler(t *testing.T) {
	// setup
	before(testdb)
	defer teardown(testdb)
	r := NewMainHandler(NewHandler(NewDB(NewFile(testdb))))
	srv := httptest.NewServer(r)

	// act
	resp, err := http.Get(fmt.Sprintf("%s/version", srv.URL))
	if err != nil {
		t.Fatalf("error http GET %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("statusCode expected %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("error io.ReadAll: %v", err)
	}
	defer resp.Body.Close()

	info := map[string]interface{}{}
	err = json.Unmarshal(body, &info)
	if err != nil {
		t.Fatalf("error json.Unmarshal: %v", err)
	}

	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
	assert.Len(t, info, 3)
	assert.Contains(t, info, "buildTime")
	assert.Contains(t, info, "commit")
	assert.Contains(t, info, "release")
}
