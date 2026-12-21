package report

import (
	"fmt"
	"io"
	"sort"

	"github.com/Isaastnb/TidyBox/internal/organizer"
)

// Summary contains aggregate execution results for terminal output.
type Summary struct {
	Processed  int
	Completed  int
	Ignored    int
	ByCategory map[string]int
	Errors     []FileError
	DryRun     bool
}

// FileError associates an organizer failure with the affected source path.
type FileError struct {
	Path string
	Err  error
}

// Summarize aggregates organizer results and the ignored-item count from the caller.
func Summarize(results []organizer.FileResult, ignored int, dryRun bool) Summary {
	summary := Summary{
		Processed:  len(results),
		Ignored:    ignored,
		ByCategory: make(map[string]int),
		DryRun:     dryRun,
	}

	for _, result := range results {
		summary.ByCategory[result.Item.Category]++
		if result.Err != nil {
			path := result.Item.FullPath
			if path == "" {
				path = result.Item.Name
			}
			summary.Errors = append(summary.Errors, FileError{Path: path, Err: result.Err})
			continue
		}
		summary.Completed++
	}

	return summary
}

// Write formats a summary to w and returns any output error.
func Write(w io.Writer, summary Summary) error {
	if w == nil {
		return fmt.Errorf("report writer must not be nil")
	}

	mode := "execução"
	completedLabel := "Itens movidos"
	if summary.DryRun {
		mode = "simulação"
		completedLabel = "Itens simulados"
	}
	if _, err := fmt.Fprintf(w, "Resumo da %s\n", mode); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Itens processados: %d\n", summary.Processed); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s: %d\n", completedLabel, summary.Completed); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Itens ignorados: %d\n", summary.Ignored); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Itens por categoria:"); err != nil {
		return err
	}

	categories := make([]string, 0, len(summary.ByCategory))
	for category := range summary.ByCategory {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	if len(categories) == 0 {
		if _, err := fmt.Fprintln(w, "  (nenhum)"); err != nil {
			return err
		}
	}
	for _, category := range categories {
		if _, err := fmt.Fprintf(w, "  %s: %d\n", category, summary.ByCategory[category]); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w, "Falhas (%d):\n", len(summary.Errors)); err != nil {
		return err
	}
	for _, fileError := range summary.Errors {
		if _, err := fmt.Fprintf(w, "  %s: %v\n", fileError.Path, fileError.Err); err != nil {
			return err
		}
	}

	return nil
}
