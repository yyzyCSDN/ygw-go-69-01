package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	cfg := &Config{Addr: "127.0.0.1:0", DataDir: t.TempDir(), SafeDistance: 10, CraneCount: 2}
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return server
}

func TestHealth(t *testing.T) {
	server := newTestServer(t)
	mux := http.NewServeMux()
	server.registerRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte("ok")) {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestRegisterAndAllocateHTTP(t *testing.T) {
	server := newTestServer(t)
	if err := server.yardStore.Place("MSKU-HT", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	server.registerRoutes(mux)
	body, _ := json.Marshal(map[string]string{"container": "MSKU-HT", "bay": "B01", "slot": ""})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/allocate", bytes.NewReader([]byte("{}")))
	recorder = httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("allocate status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestStatusHTTP(t *testing.T) {
	server := newTestServer(t)
	mux := http.NewServeMux()
	server.registerRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["encoder_step"] == nil {
		t.Fatal("encoder step missing")
	}
}
