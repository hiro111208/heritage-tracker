package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(ctx context.Context) error {
	return s.err
}

func TestHealthHandlerReturnsOKWhenDatabasePingSucceeds(t *testing.T) {
	h := NewHealthHandler(stubPinger{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status body = %#v, want ok", body)
	}
}

func TestHealthHandlerReturnsUnavailableWhenDatabasePingFails(t *testing.T) {
	h := NewHealthHandler(stubPinger{err: errors.New("connection refused: password=secret")})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if rec.Body.String() == "" {
		t.Fatal("expected JSON body")
	}
	bodyText := rec.Body.String()
	if bodyText == "" {
		t.Fatal("expected JSON body")
	}
	if contains := bodyText; contains != "" && (stringContains(contains, "password") || stringContains(contains, "connection refused")) {
		t.Fatalf("health response leaked internals: %s", bodyText)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "unavailable" {
		t.Fatalf("status body = %#v, want unavailable", body)
	}
}

func stringContains(body, needle string) bool {
	return len(needle) > 0 && len(body) >= len(needle) && (body == needle || (func() bool {
		for i := 0; i+len(needle) <= len(body); i++ {
			if body[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})())
}
