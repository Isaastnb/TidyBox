package scanner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"io/fs"
)

type FileItem struct {
	FullPath  string
	Name      string
	Extension string
	ModTime   time.Time
}

func IsIgnored(name string, ignoreList []string) bool {
	for _, ignored := range ignoreList {
		if strings.EqualFold(ignored, name) { 
			return true 
		}
	}

	return false
}



func Scan(dir string, ignoreList []string, recursive bool, dateLayout string) ([]FileItem, error) {
	if dir == "" {
		return nil, errors.New("Não foi digitado nenhum diretório")
	}

	items := []FileItem{}

	if recursive {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}

			if dir == path {
				return nil
			}

			if d.IsDir() {
				if strings.HasPrefix(d.Name(), "."){
					return filepath.SkipDir
				}
				if IsIgnored(d.Name(), ignoreList){
					return filepath.SkipDir
				}
				if filepath.Dir(path) == filepath.Clean(dir) {
					if _, err := time.Parse(dateLayout,d.Name()); err == nil {
						return filepath.SkipDir
					}
				}

				return nil
			}

			if strings.HasPrefix(d.Name(), "."){
				return nil
			}

			if IsIgnored(d.Name(), ignoreList){
				return nil
			}

			info, err := d.Info()
			if err != nil {
				return nil
			}

			newItem := FileItem{
				FullPath: path,
				Name: d.Name(),
				Extension: strings.ToLower(filepath.Ext(d.Name())),
				ModTime: info.ModTime(),
			}

			items = append(items, newItem)
			return nil

		})
		
		if err != nil {
			return nil, fmt.Errorf("Erro ao realizar varredura recursiva: %w", err)
		}
		
	} else {
		entries ,err := os.ReadDir(dir)
		if err != nil{
			return nil, fmt.Errorf("Erro ao ler o diretório: %w", err)
		}

		for _, entry := range entries {
			if entry.IsDir(){
				continue
			}
			if strings.HasPrefix(entry.Name(), "."){
				continue
			}
			if IsIgnored(entry.Name(), ignoreList){
				continue
			}

			info, err := entry.Info()
			if err != nil {
				return nil, fmt.Errorf("informations not found: %w", err)
			}

			file := FileItem{
				FullPath: filepath.Join(dir, entry.Name()),
				Name: entry.Name(),
				Extension: strings.ToLower(filepath.Ext(entry.Name())),
				ModTime: info.ModTime(),
			}

			items = append(items, file)
		}	
	}

	return items,nil
}
