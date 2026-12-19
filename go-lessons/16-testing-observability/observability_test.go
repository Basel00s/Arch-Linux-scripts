package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func TestHealthHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	testHealthHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	if strings.TrimSpace(response.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("unexpected body: %s", response.Body.String())
	}
}

func BenchmarkHealthHandler(b *testing.B) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	for i := 0; i < b.N; i++ {
		response := httptest.NewRecorder()
		testHealthHandler(response, request)
	}
}
