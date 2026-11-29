package main

import (
	"context"
	"strings"
	"testing"

	"github.com/A-L-L-A-H/mw-ww/internal/guard"
)

func TestCliCoverageHelpers(t *testing.T) {
	// 1. formatBytes coverage
	if got := formatBytes(500); got != "500 B" {
		t.Fatalf("formatBytes(500) = %q", got)
	}
	if got := formatBytes(2048); got != "2.0 KB" {
		t.Fatalf("formatBytes(2048) = %q", got)
	}
	if got := formatBytes(2 * 1024 * 1024); got != "2.0 MB" {
		t.Fatalf("formatBytes(2MB) = %q", got)
	}
	if got := formatBytes(3 * 1024 * 1024 * 1024); got != "3.00 GB" {
		t.Fatalf("formatBytes(3GB) = %q", got)
	}

	// 2. hasBlockingLock coverage
	if hasBlockingLock(nil) {
		t.Fatal("expected false for empty locks")
	}
	if hasBlockingLock([]guard.ProcessReport{{Name: "test", Blocking: false}}) {
		t.Fatal("expected false for non-blocking lock")
	}
	if !hasBlockingLock([]guard.ProcessReport{{Name: "test", Blocking: true}}) {
		t.Fatal("expected true for blocking lock")
	}

	// 3. resolveSafeTargets coverage
	tmp := t.TempDir()
	targets, skipped, err := resolveSafeTargets(tmp)
	if err != nil || len(targets) != 1 || len(skipped) != 0 {
		t.Fatalf("resolveSafeTargets(tmp): targets=%v skipped=%v err=%v", targets, skipped, err)
	}

	// 4. resolveSafeTargets with protected path
	_, _, err = resolveSafeTargets("C:\\Windows\\System32")
	if err == nil {
		t.Fatal("expected error for protected path")
	}

	// 5. postNtfy invalid url error
	if err := postNtfy(context.Background(), "invalid-url", "msg"); err == nil || !strings.Contains(err.Error(), "must start with http") {
		t.Fatalf("expected error for invalid ntfy url: %v", err)
	}
}
