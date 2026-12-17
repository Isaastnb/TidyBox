package organizer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Isaastnb/TidyBox/internal/scanner"
)

func TestOrganizeMovesWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	target := filepath.Join(root, "target")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatalf("create source directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(target, "2026-12", "Documents"), 0o755); err != nil {
		t.Fatalf("create destination directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "2026-12", "Documents", "report.pdf"), []byte("existing"), 0o644); err != nil {
		t.Fatalf("create existing destination file: %v", err)
	}

	sourcePath := filepath.Join(source, "report.pdf")
	if err := os.WriteFile(sourcePath, []byte("new"), 0o644); err != nil {
		t.Fatalf("create source file: %v", err)
	}

	results := Organize(target, []scanner.FileItem{{
		FullPath: sourcePath,
		Name:     "report.pdf",
		Date:     "2026-12",
		Category: "Documents",
	}}, false)

	if results[0].Err != nil {
		t.Fatalf("Organize() returned error: %v", results[0].Err)
	}
	wantDestination := filepath.Join(target, "2026-12", "Documents", "report_1.pdf")
	if results[0].DestinationPath != wantDestination {
		t.Errorf("DestinationPath = %q, want %q", results[0].DestinationPath, wantDestination)
	}
	if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
		t.Errorf("source file still exists or could not be checked: %v", err)
	}
	if got, err := os.ReadFile(wantDestination); err != nil {
		t.Fatalf("read moved file: %v", err)
	} else if string(got) != "new" {
		t.Errorf("moved file contents = %q, want %q", got, "new")
	}
	if got, err := os.ReadFile(filepath.Join(target, "2026-12", "Documents", "report.pdf")); err != nil {
		t.Fatalf("read existing destination file: %v", err)
	} else if string(got) != "existing" {
		t.Errorf("existing file contents = %q, want %q", got, "existing")
	}
}

func TestOrganizeResolvesChainedConflictsWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	destinationDir := filepath.Join(target, "2026-12", "Documents")
	if err := os.MkdirAll(destinationDir, 0o755); err != nil {
		t.Fatalf("create destination directory: %v", err)
	}

	for name, content := range map[string]string{
		"report.pdf":   "original",
		"report_1.pdf": "first conflict",
	} {
		if err := os.WriteFile(filepath.Join(destinationDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("create existing destination file %q: %v", name, err)
		}
	}

	sourcePath := filepath.Join(root, "report.pdf")
	if err := os.WriteFile(sourcePath, []byte("new file"), 0o644); err != nil {
		t.Fatalf("create source file: %v", err)
	}

	results := Organize(target, []scanner.FileItem{{
		FullPath: sourcePath,
		Name:     "report.pdf",
		Date:     "2026-12",
		Category: "Documents",
	}}, false)

	if results[0].Err != nil {
		t.Fatalf("Organize() returned error: %v", results[0].Err)
	}
	wantDestination := filepath.Join(destinationDir, "report_2.pdf")
	if results[0].DestinationPath != wantDestination {
		t.Fatalf("DestinationPath = %q, want %q", results[0].DestinationPath, wantDestination)
	}

	for name, wantContent := range map[string]string{
		"report.pdf":   "original",
		"report_1.pdf": "first conflict",
		"report_2.pdf": "new file",
	} {
		gotContent, err := os.ReadFile(filepath.Join(destinationDir, name))
		if err != nil {
			t.Fatalf("read destination file %q: %v", name, err)
		}
		if string(gotContent) != wantContent {
			t.Errorf("%s contents = %q, want %q", name, gotContent, wantContent)
		}
	}
}

func TestOrganizeDryRunReservesDestinationsWithoutDiskChanges(t *testing.T) {
	root := t.TempDir()
	sourceA := filepath.Join(root, "a", "image.jpg")
	sourceB := filepath.Join(root, "b", "image.jpg")
	for _, path := range []string{sourceA, sourceB} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create source directory: %v", err)
		}
		if err := os.WriteFile(path, []byte("image"), 0o644); err != nil {
			t.Fatalf("create source file: %v", err)
		}
	}

	target := filepath.Join(root, "target")
	items := []scanner.FileItem{
		{FullPath: sourceA, Name: "image.jpg", Date: "2026-12", Category: "Images"},
		{FullPath: sourceB, Name: "image.jpg", Date: "2026-12", Category: "Images"},
	}
	results := Organize(target, items, true)

	for i, result := range results {
		if result.Err != nil {
			t.Fatalf("Organize() result %d returned error: %v", i, result.Err)
		}
	}
	if want := filepath.Join(target, "2026-12", "Images", "image.jpg"); results[0].DestinationPath != want {
		t.Errorf("first DestinationPath = %q, want %q", results[0].DestinationPath, want)
	}
	if want := filepath.Join(target, "2026-12", "Images", "image_1.jpg"); results[1].DestinationPath != want {
		t.Errorf("second DestinationPath = %q, want %q", results[1].DestinationPath, want)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("dry-run created target directory or could not be checked: %v", err)
	}
	for _, path := range []string{sourceA, sourceB} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("dry-run changed source file %q: %v", path, err)
		}
	}
}

func TestOrganizeContinuesAfterSourceErrorWithoutCreatingItsDestination(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	missingSource := filepath.Join(root, "missing.txt")
	validSource := filepath.Join(root, "valid.txt")
	if err := os.WriteFile(validSource, []byte("valid"), 0o644); err != nil {
		t.Fatalf("create valid source file: %v", err)
	}

	items := []scanner.FileItem{
		{FullPath: missingSource, Name: "missing.txt", Date: "missing-date", Category: "Documents"},
		{FullPath: validSource, Name: "valid.txt", Date: "2026-12", Category: "Documents"},
	}
	results := Organize(target, items, false)

	if results[0].Err == nil {
		t.Fatal("Organize() did not report the missing source")
	}
	if results[1].Err != nil {
		t.Fatalf("Organize() stopped after the first error: %v", results[1].Err)
	}
	if _, err := os.Stat(filepath.Join(target, "missing-date")); !os.IsNotExist(err) {
		t.Errorf("destination for failed source was created or could not be checked: %v", err)
	}
	if _, err := os.Stat(results[1].DestinationPath); err != nil {
		t.Errorf("valid source was not moved after prior error: %v", err)
	}
}

func TestOrganizeContinuesAfterDirectoryCreationError(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("create target directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "blocked-date"), []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("create blocking file: %v", err)
	}

	firstSource := filepath.Join(root, "first.txt")
	secondSource := filepath.Join(root, "second.txt")
	for _, path := range []string{firstSource, secondSource} {
		if err := os.WriteFile(path, []byte("content"), 0o644); err != nil {
			t.Fatalf("create source file: %v", err)
		}
	}

	items := []scanner.FileItem{
		{FullPath: firstSource, Name: "first.txt", Date: "blocked-date", Category: "Documents"},
		{FullPath: secondSource, Name: "second.txt", Date: "2026-12", Category: "Documents"},
	}
	results := Organize(target, items, false)

	if results[0].Err == nil {
		t.Fatal("Organize() did not report the directory creation error")
	}
	if results[1].Err != nil {
		t.Fatalf("Organize() stopped after the directory creation error: %v", results[1].Err)
	}
	if _, err := os.Stat(results[1].DestinationPath); err != nil {
		t.Errorf("second source was not moved after prior error: %v", err)
	}
}
