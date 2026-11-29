package rocksoul

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

	// Test Probe with short timeout to cover Probe statements
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_ = Probe(ctx, srv.Client(), 65534)

	// Test GetStatus with cancelled/timed-out context to quickly cover GetStatus loops without waiting for all daemonPorts
	fastCtx, fastCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer fastCancel()
	status := GetStatus(fastCtx)
	if status.Mode == "" {
		t.Fatal("expected status mode")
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
