package report

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Isaastnb/TidyBox/internal/organizer"
	"github.com/Isaastnb/TidyBox/internal/scanner"
)

func TestWriteEmptyExecution(t *testing.T) {
	summary := Summarize(nil, 0, false)
	var output bytes.Buffer
	if err := Write(&output, summary); err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	for _, want := range []string{
		"Resumo da execução",
		"Itens processados: 0",
		"Itens movidos: 0",
		"Itens ignorados: 0",
		"Itens por categoria:\n  (nenhum)",
		"Falhas (0):",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report does not contain %q:\n%s", want, output.String())
		}
	}
}

func TestWriteGroupsResultsByCategory(t *testing.T) {
	results := []organizer.FileResult{
		{Item: scanner.FileItem{FullPath: "/files/a.jpg", Category: "Imagens"}},
		{Item: scanner.FileItem{FullPath: "/files/b.pdf", Category: "Documentos"}},
		{Item: scanner.FileItem{FullPath: "/files/c.png", Category: "Imagens"}},
	}
	summary := Summarize(results, 2, false)

	if summary.Processed != 3 || summary.Completed != 3 || summary.Ignored != 2 {
		t.Fatalf("unexpected summary totals: %+v", summary)
	}
	if summary.ByCategory["Imagens"] != 2 || summary.ByCategory["Documentos"] != 1 {
		t.Fatalf("unexpected category counts: %v", summary.ByCategory)
	}

	var output bytes.Buffer
	if err := Write(&output, summary); err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}
	text := output.String()
	documentIndex := strings.Index(text, "Documentos: 1")
	imageIndex := strings.Index(text, "Imagens: 2")
	if documentIndex < 0 || imageIndex < 0 || documentIndex > imageIndex {
		t.Errorf("categories are not sorted:\n%s", output.String())
	}
}

func TestWriteDryRunReportsSimulatedItems(t *testing.T) {
	results := []organizer.FileResult{
		{Item: scanner.FileItem{FullPath: "/files/a.jpg", Category: "Imagens"}},
		{Item: scanner.FileItem{FullPath: "/files/b.jpg", Category: "Imagens"}},
	}
	var output bytes.Buffer
	if err := Write(&output, Summarize(results, 1, true)); err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	for _, want := range []string{
		"Resumo da simulação",
		"Itens processados: 2",
		"Itens simulados: 2",
		"Itens ignorados: 1",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report does not contain %q:\n%s", want, output.String())
		}
	}
	if strings.Contains(output.String(), "Itens movidos:") {
		t.Errorf("dry-run report says files were moved:\n%s", output.String())
	}
}

func TestWriteReportsFileErrorsAndContinuedResults(t *testing.T) {
	results := []organizer.FileResult{
		{
			Item: scanner.FileItem{FullPath: "/files/falha.pdf", Category: "Documentos"},
			Err:  errors.New("permissão negada"),
		},
		{Item: scanner.FileItem{FullPath: "/files/sucesso.pdf", Category: "Documentos"}},
	}
	summary := Summarize(results, 0, false)
	if summary.Processed != 2 || summary.Completed != 1 || len(summary.Errors) != 1 {
		t.Fatalf("unexpected summary after a file error: %+v", summary)
	}

	var output bytes.Buffer
	if err := Write(&output, summary); err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}
	for _, want := range []string{
		"Falhas (1):",
		"/files/falha.pdf: permissão negada",
		"Itens movidos: 1",
		"Documentos: 2",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("report does not contain %q:\n%s", want, output.String())
		}
	}
}
