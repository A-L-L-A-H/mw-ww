package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/A-L-L-A-H/mw-ww/internal/guard"
)

func TestAppMethodsCoverage(t *testing.T) {
	app := NewApp()
	ctx := context.Background()
	app.startup(ctx)

	t.Log("HomeDir")
	if got := app.HomeDir(); got == "" {
		t.Fatal("expected non-empty HomeDir")
	}

	t.Log("ResolvePath")
	rawPath := "some/relative/path"
	resolved := app.ResolvePath(rawPath)
	if !filepath.IsAbs(resolved) {
		t.Fatalf("expected absolute path, got %q", resolved)
	}

	t.Log("ScanPath")
	tmp := t.TempDir()
	report, err := app.ScanPath(tmp, 2)
	if err != nil {
		t.Fatalf("ScanPath: %v", err)
	}
	if report.RootPath != tmp {
		t.Fatalf("unexpected root path: %s", report.RootPath)
	}

	t.Log("DryRun")
	dry, err := app.DryRun([]string{tmp})
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	if len(dry.Paths) != 1 {
		t.Fatalf("unexpected dry result: %+v", dry)
	}

	t.Log("Clean")
	cleanRes, err := app.Clean([]string{tmp})
	if err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if len(cleanRes.Paths) != 1 {
		t.Fatalf("unexpected clean res: %+v", cleanRes)
	}

	t.Log("ConfirmGuard")
	dec, err := app.ConfirmGuard(tmp, guard.GuardConfirmation{OptInOverride: true})
	if err != nil || !dec.Allowed {
		t.Fatalf("unexpected ConfirmGuard: %+v err=%v", dec, err)
	}

	t.Log("History & LabNotesPath")
	_ = app.LabNotesPath()
	_, _ = app.History(10)
	_, _ = app.History(0)

	t.Log("Empty notes app")
	emptyApp := NewApp()
	if emptyApp.LabNotesPath() != "" {
		t.Fatal("expected empty LabNotesPath")
	}
	if h, _ := emptyApp.History(10); len(h) != 0 {
		t.Fatal("expected empty history")
	}
}
