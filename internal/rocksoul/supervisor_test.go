package rocksoul

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeMode(t *testing.T) {
	if NormalizeMode("DX") != "dx" || NormalizeMode("developer") != "dx" || NormalizeMode("User") != "user" {
		t.Fatal("mode normalization")
	}
}

func TestProbeAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()
	if !ProbeURL(context.Background(), srv.Client(), srv.URL) {
		t.Fatal("probe failed")
	}
}

func TestCheckReleasesFallback(t *testing.T) {
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`[{"tag_name":"v1"}]`)) }))
	defer fallback.Close()
	primary := httptest.NewServer(http.NotFoundHandler())
	defer primary.Close()
	got, err := CheckReleases(context.Background(), primary.URL, fallback.URL)
	if err != nil || len(got) != 1 || got[0].TagName != "v1" {
		t.Fatalf("fallback: %#v %v", got, err)
	}
}
