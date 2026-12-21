package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Isaastnb/TidyBox/internal/config"
	"github.com/Isaastnb/TidyBox/internal/organizer"
	"github.com/Isaastnb/TidyBox/internal/report"
	"github.com/Isaastnb/TidyBox/internal/scanner"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("tidybox", flag.ContinueOnError)
	flags.SetOutput(stderr)

	dryRun := flags.Bool("dry-run", false, "simula a organização sem mover arquivos")
	recursive := flags.Bool("recursive", false, "varre também os subdiretórios")
	configPath := flags.String("config", "config.json", "caminho do arquivo de configuração")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if flags.NArg() > 1 {
		fmt.Fprintln(stderr, "informe apenas um diretório-alvo")
		return 2
	}
	targetDir := "."
	if flags.NArg() == 1 {
		targetDir = flags.Arg(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "não foi possível carregar a configuração: %v\n", err)
		return 1
	}

	items, err := scanner.Scan(targetDir, cfg.Ignored, *recursive, scanner.ClassificationConfig{
		DateLayout:       cfg.DateFormat,
		StandardCategory: cfg.DefaultCategory,
		CategoryByExt:    cfg.Extensions,
	})
	if err != nil {
		fmt.Fprintf(stderr, "não foi possível varrer o diretório: %v\n", err)
		return 1
	}

	results := organizer.Organize(targetDir, items, *dryRun)
	summary := report.Summarize(results, 0, *dryRun)
	if err := report.Write(stdout, summary); err != nil {
		fmt.Fprintf(stderr, "não foi possível escrever o relatório: %v\n", err)
		return 1
	}
	if len(summary.Errors) > 0 {
		return 1
	}

	return 0
}
