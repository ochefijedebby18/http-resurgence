package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPingAPI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rec := httptest.NewRecorder()

	pingAPIHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if rec.Body.String() != "pong" {
		t.Fatalf("expected body pong, got %q", rec.Body.String())
	}
}

func TestGreetAPI(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"default greeting", "/api/v1/greet", "Greetings, Stranger!"},
		{"personalized greeting", "/api/v1/greet?name=Angel", "Greetings, Angel!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()

			greetAPIHandler(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}

			if rec.Body.String() != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, rec.Body.String())
			}
		})
	}
}

func TestAPIRejectsPost(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"ping", pingAPIHandler},
		{"greet", greetAPIHandler},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/"+tt.name, nil)
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected status 405, got %d", rec.Code)
			}

			if got := rec.Header().Get("Allow"); got != http.MethodGet {
				t.Fatalf("expected Allow: GET, got %q", got)
			}
		})
	}
}
