package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name    string
		allowed string
		origin  string
		want    string // expected Access-Control-Allow-Origin
	}{
		{"wildcard allows everything", "*", "https://example.com", "*"},
		{"wildcard inside a list allows everything", "https://rudulin.org, *", "chrome-extension://abc", "*"},
		{"apex domain", "https://rudulin.org,https://*.rudulin.org", "https://rudulin.org", "https://rudulin.org"},
		{"subdomain", "https://rudulin.org,https://*.rudulin.org", "https://connect.rudulin.org", "https://connect.rudulin.org"},
		{"nested subdomain", "https://*.rudulin.org", "https://a.friends.rudulin.org", "https://a.friends.rudulin.org"},
		{"wildcard does not match the apex", "https://*.rudulin.org", "https://rudulin.org", ""},
		{"lookalike domain is rejected", "https://rudulin.org,https://*.rudulin.org", "https://evilrudulin.org", ""},
		{"suffix trick is rejected", "https://*.rudulin.org", "https://connect.rudulin.org.evil.com", ""},
		{"scheme must match", "https://*.rudulin.org", "http://connect.rudulin.org", ""},
		{"entry without scheme matches both", "rudulin.org, *.rudulin.org", "http://friends.rudulin.org", "http://friends.rudulin.org"},
		{"port on a subdomain", "*.rudulin.org", "https://connect.rudulin.org:8443", "https://connect.rudulin.org:8443"},
		{"other origin", "https://rudulin.org", "https://example.com", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCORSMiddleware(tt.allowed, next)
			req := httptest.NewRequest(http.MethodGet, "/api/domains", nil)
			req.Header.Set("Origin", tt.origin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.want {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, tt.want)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
		})
	}

	t.Run("preflight", func(t *testing.T) {
		h := newCORSMiddleware("https://*.rudulin.org", next)

		req := httptest.NewRequest(http.MethodOptions, "/api/items", nil)
		req.Header.Set("Origin", "https://connect.rudulin.org")
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "authorization")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Headers") != "authorization" {
			t.Fatalf("allowed preflight: status=%d headers=%v", rec.Code, rec.Header())
		}

		req = httptest.NewRequest(http.MethodOptions, "/api/items", nil)
		req.Header.Set("Origin", "https://example.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("foreign preflight: status=%d, want 403", rec.Code)
		}
	})

	t.Run("no origin header passes through", func(t *testing.T) {
		h := newCORSMiddleware("https://rudulin.org", next)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/domains", nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("unexpected response: %d %v", rec.Code, rec.Header())
		}
	})
}
