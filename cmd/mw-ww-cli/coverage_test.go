package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/A-L-L-A-H/mw-ww/internal/guard"
)

func TestAuditAndCLIErrorPathsCoverage(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("NTFY_TOPIC_URL", "")

	report := buildAuditReport()
	if report.GeneratedAt == "" {
		t.Fatal("expected generated audit timestamp")
	}

	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), nil, &stdout, &stderr); code != 0 {
		t.Fatalf("default audit failed: code=%d err=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "mw-ww Audit") {
		t.Fatalf("unexpected default audit output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("--version failed: code=%d err=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "mw-ww-cli") {
		t.Fatalf("unexpected version output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{"--drives", "--audit"}, &stdout, &stderr); code != 2 {
		t.Fatalf("expected invalid mode exit 2, got %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	missing := filepath.Join(root, "missing-scan-root")
	if code := run(context.Background(), []string{"--scan", missing}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected failed scan exit 1, got %d err=%s", code, stderr.String())
	}
}

func TestFormatBytesAndHelpersCoverage(t *testing.T) {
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
