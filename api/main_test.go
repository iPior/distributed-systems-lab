package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthzInstance(t *testing.T) {
	for _, id := range []string{"dsl-node-02", "dsl-node-03"} {
		rec := httptest.NewRecorder()
		newAPIHandler(id).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || body["status"] != "ok" || body["instance"] != id {
			t.Fatalf("instance %q: got %d %s", id, rec.Code, rec.Body.String())
		}
	}
}

func TestInstanceHeader(t *testing.T) {
	const id = "dsl-node-02"
	handler := newAPIHandler(id)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/healthz", "", 200},
		{"POST", "/tasks", `{"title":"alpha"}`, 201},
		{"GET", "/tasks/1", "", 200},
		{"GET", "/tasks/2", "", 404},
		{"POST", "/tasks", "{", 400},
		{"GET", "/unknown", "", 404},
		{"DELETE", "/tasks/1", "", 405},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		got := rec.Result().Header.Get("X-Instance-ID")
		if rec.Code != tc.status || got != id {
			t.Errorf("%s %s: got status %d and instance %q, want %d and %q", tc.method, tc.path, rec.Code, got, tc.status, id)
		}
	}
}
