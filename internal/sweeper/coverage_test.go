package sweeper

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClassifyRustAndTargets(t *testing.T) {
	root := t.TempDir()
	repoDir := filepath.Join(root, "sample-rust")
	if err := os.MkdirAll(filepath.Join(repoDir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "Cargo.toml"), []byte("[package]\nname = \"sample\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "src", "main.rs"), []byte("fn main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(repoDir, "target")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if !isRustTarget(targetDir) {
		t.Fatalf("expected %s to be classified as a Rust target", targetDir)
	}
	cat, safety := ClassifyPath(targetDir)
	if safety != SafetySafe || cat != "Rust Build Artifacts" {
		t.Fatalf("unexpected classification: cat=%q safety=%q", cat, safety)
	}

	notes := &LabNotes{path: filepath.Join(root, "lab-notes.csv")}
	if !strings.HasSuffix(notes.Path(), "lab-notes.csv") {
		t.Fatalf("unexpected notes path: %s", notes.Path())
	}
	if err := notes.Append(HistoryRecord{When: time.Now().Format(time.RFC3339), Kind: "scan", Root: root}); err != nil {
		t.Fatalf("Append: %v", err)
	}
}

func TestDriveAndLabNotesHelpersCoverage(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("APPDATA", root)

	knownTarget := filepath.Join(root, "AppData", "Local", "Temp")
	if err := os.MkdirAll(knownTarget, 0o755); err != nil {
		t.Fatalf("create known target: %v", err)
	}

	if drives := ListDrives(); len(drives) == 0 {
		t.Fatal("expected at least one drive")
	}
	if targets := KnownTargets(); len(targets) == 0 {
		t.Fatal("expected at least one known target")
	}

	notes, err := OpenLabNotes()
	if err != nil || notes == nil {
		t.Fatalf("OpenLabNotes: notes=%v err=%v", notes, err)
	}
	RecordScan(root, 7, 2, 3)
	records, err := notes.Read(10)
	if err != nil || len(records) == 0 {
		t.Fatalf("Read after RecordScan: records=%v err=%v", records, err)
	}

	root2 := t.TempDir()
	sub := filepath.Join(root2, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "test.txt"), []byte("hello world"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := ScanDirectory(context.Background(), root2, 2, 50)
	if err != nil {
		t.Fatalf("ScanDirectory: %v", err)
	}
	if report.RootPath != root2 || len(report.TopDirectories) == 0 {
		t.Fatalf("unexpected scan report: %+v", report)
	}
}
