package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndVersionEndpoints(t *testing.T) {
	handler := newHandler()
	cases := []struct {
		path    string
		status  string
		version string
	}{
		{path: "/healthz", status: "ok"},
		{path: "/version", status: "ok", version: version},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusOK)
			}
			var body response
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Status != tc.status {
				t.Fatalf("body status = %q, want %q", body.Status, tc.status)
			}
			if body.Version != tc.version {
				t.Fatalf("version = %q, want %q", body.Version, tc.version)
			}
		})
	}
}

func TestUnknownEndpointReturnsNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
