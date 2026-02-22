package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	homeHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Hello") {
		t.Errorf("expected 'Hello' in response body")
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ok") {
		t.Errorf("expected 'ok' in response body")
	}
}

func deathHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "you are dead!", http.StatusInternalServerError)
}

func TestDeathHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/death", nil)
	w := httptest.NewRecorder()

	deathHandler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("death!")
	}
}

