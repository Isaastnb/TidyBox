package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	DateFormat      string            `json:"date_format"`
	DefaultCategory string            `json:"default_category"`
	Extensions      map[string]string `json:"extensions"`
	Ignored         []string          `json:"ignored"`
}

func Default() Config {
	return Config{
		DateFormat:      "2006-01",
		DefaultCategory: "Outros",
		Extensions: map[string]string{
			".pdf":  "Documentos",
			".doc":  "Documentos",
			".docx": "Documentos",
			".txt":  "Documentos",
			".jpg":  "Imagens",
			".jpeg": "Imagens",
			".png":  "Imagens",
			".mp4":  "Vídeos",
			".mp3":  "Audio",
			".zip":  "Compactados",
		},
		Ignored: []string{".git", "node_modules"},
	}
}

func normalizeExt(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		return "." + ext
	}
	return ext
}

func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, errors.New("caminho do arquivo de configuracao vazio")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := Default()
			if saveErr := Save(path, cfg); saveErr != nil {
				return Config{}, fmt.Errorf("criando config padrao: %w", saveErr)
			}
			return cfg, nil
		}

		return Config{}, fmt.Errorf("lendo config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("interpretando JSON de config: %w", err)
	}

	if strings.TrimSpace(cfg.DefaultCategory) == "" {
		cfg.DefaultCategory = "Outros"
	} else {
		cfg.DefaultCategory = strings.TrimSpace(cfg.DefaultCategory)
	}

	if strings.TrimSpace(cfg.DateFormat) == "" {
		cfg.DateFormat = "2006-01"
	} else {
		cfg.DateFormat = strings.TrimSpace(cfg.DateFormat)
	}

	normalizedExts := make(map[string]string, len(cfg.Extensions))
	for ext, cat := range cfg.Extensions {
		normExt := normalizeExt(ext)
		normCat := strings.TrimSpace(cat)
		if normExt == "" || normCat == "" {
			continue
		}
		normalizedExts[normExt] = normCat
	}
	cfg.Extensions = normalizedExts

	if cfg.Ignored == nil {
		cfg.Ignored = []string{}
	}

	return cfg, nil
}

func Save(path string, cfg Config) error {
	if path == "" {
		return errors.New("caminho do arquivo de configuracao vazio")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("criando diretorio de config: %w", err)
	}

	content, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("serializando JSON de config: %w", err)
	}

	content = append(content, '\n')

	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("escrevendo arquivo de config: %w", err)
	}

	return nil
}
