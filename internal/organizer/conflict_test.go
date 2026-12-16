package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConflictResolverUsesIncrementalSuffixAndPreservesExtension(t *testing.T) {
	destination := t.TempDir()
	for _, name := range []string{"report.pdf", "report_1.pdf"} {
		if err := os.WriteFile(filepath.Join(destination, name), []byte("existing"), 0o644); err != nil {
			t.Fatalf("create existing file %q: %v", name, err)
		}
	}

	resolver := newConflictResolver()
	got, err := resolver.resolve(destination, "report.pdf", false)
	if err != nil {
		t.Fatalf("resolve filename: %v", err)
	}
	if want := filepath.Join(destination, "report_2.pdf"); got != want {
		t.Errorf("resolve() = %q, want %q", got, want)
	}
}

func TestConflictResolverHandlesNamesWithoutExtension(t *testing.T) {
	destination := t.TempDir()
	if err := os.WriteFile(filepath.Join(destination, "README"), []byte("existing"), 0o644); err != nil {
		t.Fatalf("create existing file: %v", err)
	}

	got, err := newConflictResolver().resolve(destination, "README", false)
	if err != nil {
		t.Fatalf("resolve filename: %v", err)
	}
	if want := filepath.Join(destination, "README_1"); got != want {
		t.Errorf("resolve() = %q, want %q", got, want)
	}
}

func TestConflictResolverReservesDryRunDestinations(t *testing.T) {
	destination := t.TempDir()
	resolver := newConflictResolver()

	first, err := resolver.resolve(destination, "image.jpg", true)
	if err != nil {
		t.Fatalf("resolve first filename: %v", err)
	}
	second, err := resolver.resolve(destination, "image.jpg", true)
	if err != nil {
		t.Fatalf("resolve second filename: %v", err)
	}

	if want := filepath.Join(destination, "image.jpg"); first != want {
		t.Errorf("first resolve() = %q, want %q", first, want)
	}
	if want := filepath.Join(destination, "image_1.jpg"); second != want {
		t.Errorf("second resolve() = %q, want %q", second, want)
	}
}

func TestConflictResolverReturnsUnexpectedFilesystemErrors(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(destination, []byte("file"), 0o644); err != nil {
		t.Fatalf("create destination blocker: %v", err)
	}

	_, err := newConflictResolver().resolve(destination, "report.pdf", true)
	if err == nil {
		t.Fatal("resolve() succeeded despite an invalid destination path")
	}
}
