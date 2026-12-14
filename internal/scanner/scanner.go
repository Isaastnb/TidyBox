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

type ClassificationConfig struct {
	DateLayout string
	StandardCategory string
	CategoryByExt map[string]string
}

func BuildFileItem(fullpath string, name string, extension string, modtime time.Time, date string, category string) FileItem {
	file := FileItem {
		FullPath: fullpath,
		Name: name,
		Extension: extension,
		ModTime: modtime,
		Date: date,
		Category: category,
	}

	return file
}

func ResolveDateLayout(layout string)string{
	if layout == ""{
		layout = "2006-01"
	}

	return layout
}

type FileItem struct {
	FullPath  string
	Name      string
	Extension string
	ModTime   time.Time
	Date	string
	Category string   
}

func FormatDate(modTime time.Time, layout string) string {
	layout = ResolveDateLayout(layout)
	formattedLayout := modTime.Format(layout)

	return formattedLayout
}

func ResolveCategory(ext string, categories map[string]string, defaultCategory string) string {
	ext = strings.ToLower(ext)

	if category, ok := categories[ext]; ok && category != "" {
		return category
	}

	if defaultCategory == "" {
		return "Outros"
	}

	return defaultCategory
}

func IsIgnored(name string, ignoreList []string) bool {
	for _, ignored := range ignoreList {
		if strings.EqualFold(ignored, name) { 
			return true 
		}
	}

	return false
}



func Scan(dir string, ignoreList []string, recursive bool, cfg ClassificationConfig) ([]FileItem, error) {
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
					if _, err := time.Parse(ResolveDateLayout(cfg.DateLayout),d.Name()); err == nil {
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

			
			newItem := BuildFileItem(path,d.Name(),strings.ToLower(filepath.Ext(d.Name())),info.ModTime(), FormatDate(info.ModTime(),cfg.DateLayout),
			ResolveCategory(filepath.Ext(d.Name()), cfg.CategoryByExt, cfg.StandardCategory))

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
				continue
			}

			file := BuildFileItem(filepath.Join(dir, entry.Name()),entry.Name(),strings.ToLower(filepath.Ext(entry.Name())),
			info.ModTime(),FormatDate(info.ModTime(), cfg.DateLayout), ResolveCategory(filepath.Ext(entry.Name()), cfg.CategoryByExt, cfg.StandardCategory) )

			items = append(items, file)
		}	
	}

	return items,nil
}
