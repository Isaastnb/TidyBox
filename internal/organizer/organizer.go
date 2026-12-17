package organizer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Isaastnb/TidyBox/internal/scanner"
)

type FileResult struct {
	Item            scanner.FileItem
	DestinationPath string
	Err             error
}

func Organize(targetDir string, items []scanner.FileItem, dryRun bool) []FileResult {
	results := make([]FileResult, len(items))
	resolver := newConflictResolver()

	for i, item := range items {
		result := FileResult{Item: item}
		results[i] = result

		if targetDir == "" {
			results[i].Err = fmt.Errorf("target directory must not be empty")
			continue
		}

		sourceInfo, err := os.Lstat(item.FullPath)
		if err != nil {
			results[i].Err = fmt.Errorf("inspect source %q: %w", item.FullPath, err)
			continue
		}
		if sourceInfo.IsDir() {
			results[i].Err = fmt.Errorf("source %q is a directory", item.FullPath)
			continue
		}

		destinationDir := filepath.Join(targetDir, item.Date, item.Category)
		destinationPath, err := resolver.resolve(destinationDir, item.Name, dryRun)
		if err != nil {
			results[i].Err = fmt.Errorf("resolve destination for %q: %w", item.FullPath, err)
			continue
		}
		results[i].DestinationPath = destinationPath

		if dryRun {
			continue
		}

		if err := os.MkdirAll(destinationDir, 0o755); err != nil {
			results[i].Err = fmt.Errorf("create destination directory %q: %w", destinationDir, err)
			continue
		}
		if err := os.Rename(item.FullPath, destinationPath); err != nil {
			results[i].Err = fmt.Errorf("move %q to %q: %w", item.FullPath, destinationPath, err)
		}
	}

	return results
}
