package scanner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileItem struct {
	FullPath  string
	Name      string
	Extension string
	ModTime   time.Time
}

func Scan(dir string, ignoreList []string) ([]FileItem, error) {
	if dir == "" {
		return nil, errors.New("Não foi digitado nenhum diretório")
	}

	items := []FileItem{}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("Erro ao ler o diretório: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if strings.EqualFold(entry.Name(), "config.json") {
			continue
		}

		isIgnored := false
		for _, ignored := range ignoreList {
			if strings.EqualFold(entry.Name(), ignored) {
				isIgnored = true
				break
			}
		}

		if isIgnored {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("informations not found: %w", err)
		}

		file := FileItem{
			FullPath:  filepath.Join(dir, entry.Name()),
			Name:      entry.Name(),
			Extension: filepath.Ext(strings.ToLower(entry.Name())),
			ModTime:   info.ModTime(),
		}

		items = append(items, file)
	}

	return items, nil
}
