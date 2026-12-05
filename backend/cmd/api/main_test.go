package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerHasReadHeaderTimeout(t *testing.T) {
	server := newServer(":8080")
	if server.ReadHeaderTimeout <= 0 {
		t.Fatal("ReadHeaderTimeout must be positive")
	}
}

func TestLiveReturnsOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/live", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /live status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Body.String(); got != "ok\n" {
		t.Fatalf("GET /live body = %q, want %q", got, "ok\n")
	}
}

func TestLiveRejectsOtherPath(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/unknown", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("GET /unknown status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestLiveRejectsNonGetMethod(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/live", nil)

	liveHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /live status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}
