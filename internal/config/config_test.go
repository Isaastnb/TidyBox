package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCreatesDefaultWhenMissing(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config")

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("esperava sem erro, mas veio: %v", err)
	}

	if cfg.DefaultCategory != "Outros" {
		t.Errorf("esperava categoria padrao 'Outros', veio %q", cfg.DefaultCategory)
	}

	if _, err := os.Stat(cfgPath); err != nil {
		t.Errorf("esperava que o arquivo config.json fosse criado em %s: %v", cfgPath, err)
	}

}

func TestLoadReadsCustomJSON(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	customJSON := `{
	"date_format" : "2006",
	"default_category": "Misc",
	"extensions": {".go": "Codigo"},
	"ignored": ["tmp"]
}`
	if err := os.WriteFile(cfgPath, []byte(customJSON), 0o644); err != nil {
		t.Fatalf("falha ao criar arquivo de teste: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("erro inesperado ao carregar config customizada: %v", err)
	}

	if cfg.DateFormat != "2006" {
		t.Errorf("esperava date_format '2006', veio %q", cfg.DateFormat)
	}
	if cfg.Extensions[".go"] != "Codigo" {
		t.Errorf("esperava extensao .go -> Codigo, veio %q", cfg.Extensions[".go"])
	}

}

func TestLoadFailOnInvalidJSON(t *testing.T){
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte("{json quebrado"), 0o644); err != nil {
		t.Fatalf("falha ao criar arquivo de teste: %v", err)
	}

	if _, err := Load(cfgPath); err == nil {
		t.Fatal("esperava erro ao ler JSON invalido, mas veio nil")
	}

}