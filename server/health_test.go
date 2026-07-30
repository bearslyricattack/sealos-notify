package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func TestHealthzReturnsStandardPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{
		healthCheck: func(context.Context) error { return nil },
		logger:      log.NewEntry(log.New()),
	}
	router := gin.New()
	s.setupRoutes(router)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if payload["service"] != "sealos-notify" || payload["status"] != "ok" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestHealthAliasUsesStandardPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{
		healthCheck: func(context.Context) error { return nil },
		logger:      log.NewEntry(log.New()),
	}
	router := gin.New()
	s.setupRoutes(router)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if payload["service"] != "sealos-notify" || payload["status"] != "ok" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestHealthzReportsCheckFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{
		healthCheck: func(context.Context) error { return errors.New("database offline") },
		logger:      log.NewEntry(log.New()),
	}
	router := gin.New()
	s.setupRoutes(router)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if payload["service"] != "sealos-notify" || payload["status"] != "degraded" || payload["error"] != "database offline" {
		t.Fatalf("payload = %#v", payload)
	}
}
