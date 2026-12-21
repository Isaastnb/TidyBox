package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Isaastnb/TidyBox/internal/config"
)

func TestRunAppliesConfigAndRecursiveFlag(t *testing.T) {
	targetDir := t.TempDir()
	configPath := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Config{
		DateFormat:      "2006-01",
		DefaultCategory: "Outros",
		Extensions:      map[string]string{".txt": "Texto"},
		Ignored:         []string{"ignorar"},
	}
	configData, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}

	nestedDir := filepath.Join(targetDir, "subdir")
	ignoredDir := filepath.Join(targetDir, "ignorar")
	if err := os.Mkdir(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(ignoredDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(nestedDir, "arquivo.txt")
	ignoredPath := filepath.Join(ignoredDir, "ignorado.txt")
	for _, path := range []string{sourcePath, ignoredPath} {
		if err := os.WriteFile(path, []byte("conteúdo"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--recursive", "--config", configPath, targetDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}

	destination := filepath.Join(targetDir, sourceInfo.ModTime().Format("2006-01"), "Texto", "arquivo.txt")
	if _, err := os.Stat(destination); err != nil {
		t.Fatalf("expected file at %q: %v", destination, err)
	}
	if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
		t.Fatalf("expected source file to be moved, stat error = %v", err)
	}
	movedContents, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(movedContents) != "conteúdo" {
		t.Fatalf("moved file contents = %q, want %q", movedContents, "conteúdo")
	}
	if _, err := os.Stat(ignoredPath); err != nil {
		t.Fatalf("ignored file was moved: %v", err)
	}
	if !strings.Contains(stdout.String(), "Itens movidos: 1") {
		t.Fatalf("report does not include moved item count: %q", stdout.String())
	}
}

func TestRunDryRunLeavesFileInPlace(t *testing.T) {
	targetDir := t.TempDir()
	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(configPath, config.Default()); err != nil {
		t.Fatal(err)
	}

	sourcePath := filepath.Join(targetDir, "arquivo.txt")
	if err := os.WriteFile(sourcePath, []byte("conteúdo"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--dry-run", "--config", configPath, targetDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(sourcePath); err != nil {
		t.Fatalf("dry run moved source file: %v", err)
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(sourcePath) {
		t.Fatalf("dry run created destination entries: %v", entries)
	}
	if !strings.Contains(stdout.String(), "Itens simulados: 1") {
		t.Fatalf("report does not indicate simulation: %q", stdout.String())
	}
}

func TestRunRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--unknown"},
		{"first-target", "second-target"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 2 {
			t.Errorf("run(%v) exit code = %d, want 2; stderr = %q", args, code, stderr.String())
		}
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run(--help) exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "dry-run") || stdout.Len() != 0 {
		t.Fatalf("unexpected help output: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunReportsConfigurationErrorToStderr(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(configPath, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--config", configPath}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "não foi possível carregar a configuração") {
		t.Fatalf("unexpected output: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunUsesCurrentDirectoryWhenTargetOmitted(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	targetDir := t.TempDir()
	if err := os.Chdir(targetDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(configPath, config.Default()); err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(targetDir, "arquivo.txt")
	if err := os.WriteFile(sourcePath, []byte("conteúdo"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--config", configPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
		t.Fatalf("expected file to be organized from current directory, stat error = %v", err)
	}
	if !strings.Contains(stdout.String(), "Itens movidos: 1") {
		t.Fatalf("report does not include moved item count: %q", stdout.String())
	}
}
