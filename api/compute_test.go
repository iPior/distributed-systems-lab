package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompute(t *testing.T) {
	handler := newAPIHandler("dsl-node-02")
	const mediumDigest = "de492c0e28d37706dac04897e9c825ee014b1e85bc277b3cddbd9a566451d7b6"
	for _, tc := range []struct {
		query  string
		rounds int
		digest string
	}{
		{"", 25000, mediumDigest},
		{"?size=small", 5000, "d6ed2a206e8556e00135cff9eab76d963efa8f99859e2bdd5b7ea8687dbc2902"},
		{"?size=medium", 25000, mediumDigest},
		{"?size=large", 125000, "4254766d64ee4c99ab62749d38c2d56bb01e1244d2343ab5014cadcc97f62844"},
	} {
		t.Run("compute"+tc.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", "/compute"+tc.query, nil))
			var body struct {
				Iterations int
				Digest     string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || rec.Result().Header.Get("X-Instance-ID") != "dsl-node-02" {
				t.Fatalf("unexpected response: %v", rec.Result())
			}
			if body.Iterations != tc.rounds || body.Digest != tc.digest {
				t.Fatalf("unexpected workload result: %+v", body)
			}
		})
	}
}

func TestComputeRejectsWorkOverrides(t *testing.T) {
	handler := newAPIHandler("test")
	for _, query := range []string{"iterations=999999999", "size=", "size=huge", "size=%zz", "size=small&size=large", "size=medium&iterations=1"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/compute?"+query, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", query, rec.Code)
		}
	}
}
