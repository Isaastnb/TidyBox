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

func TestLoadFailOnInvalidJSON(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte("{json quebrado"), 0o644); err != nil {
		t.Fatalf("falha ao criar arquivo de teste: %v", err)
	}

	if _, err := Load(cfgPath); err == nil {
		t.Fatal("esperava erro ao ler JSON invalido, mas veio nil")
	}

}

func TestLoadEmptyPathReturnsError(t *testing.T) {
	if _, err := Load(""); err == nil {
		t.Fatal("esperava erro ao chamar Load com caminho vazio, mas veio nil")
	}
}

func TestLoadNormalizesExtensionsAndFallback(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	rawJSON := `{
	"date_format": "",
	"default_category": "",
	"extensions": {
		"JPG": "Imagens",
		".PDF": "Documentos"
	},
	"ignored": [".git"]
}`
	if err := os.WriteFile(cfgPath, []byte(rawJSON), 0o644); err != nil {
		t.Fatalf("falha ao criar arquivo de teste: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if cfg.DateFormat != "2006-01" {
		t.Errorf("esperava DateFormat padrao '2006-01', veio %q", cfg.DateFormat)
	}
	if cfg.DefaultCategory != "Outros" {
		t.Errorf("esperava DefaultCategory padrao 'Outros', veio %q", cfg.DefaultCategory)
	}
	if cfg.Extensions[".jpg"] != "Imagens" {
		t.Errorf("esperava '.jpg' -> 'Imagens', veio %q", cfg.Extensions[".jpg"])
	}
	if cfg.Extensions[".pdf"] != "Documentos" {
		t.Errorf("esperava '.pdf' -> 'Documentos', veio %q", cfg.Extensions[".pdf"])
	}
}

func TestSaveEmptyPathReturnsError(t *testing.T) {
	if err := Save("", Default()); err == nil {
		t.Fatal("esperava erro ao chamar Save com caminho vazio, mas veio nil")
	}
}

func TestLoadIgnoresEmptyExtensionsOrCategories(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	rawJSON := `{
	"date_format": "",
	"default_category": "",
	"extensions": {
		"": "Imagens",
		".txt": " ",
		".md": "Documentos"
	},
	"ignored": []
}`
	if err := os.WriteFile(cfgPath, []byte(rawJSON), 0o644); err != nil {
		t.Fatalf("falha ao criar o arquivo de teste: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("erro inesperado ao carregar config: %v", err)
	}

	if _, ok := cfg.Extensions[""]; ok {
		t.Errorf("esperava que extensão vazia fosse ignorada, mas veio %q", cfg.Extensions[""])
	}

	if _, ok := cfg.Extensions[".txt"]; ok {
		t.Errorf("esperava que '.txt' com categoria vazia fosse ignorada, mas veio %q", cfg.Extensions[".txt"])
	}

	cat, ok := cfg.Extensions[".md"]
	if !ok {
		t.Fatal("esperava que '.md' estivesse presente em Extensions")
	}
	if cat != "Documentos" {
		t.Errorf("esperava categoria 'Documentos' para '.md', veio %q", cat)
	}
}

func TestLoadDirectoryReturnsError(t *testing.T) {
	dirPath := filepath.Join(t.TempDir(), "subpasta")
	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatalf("Erro ao realizar o teste: %v", err)
	}

	_, err := Load(dirPath)
	if err == nil {
		t.Fatalf("esperava erro ao passar um diretório para Load, mas veio nil")
	}

}
