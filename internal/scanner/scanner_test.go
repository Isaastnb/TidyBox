package scanner

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScan_FiltersAndNormalizesExtension(t *testing.T) {
	
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "relatorio.pdf"), []byte("x"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "coisa.JPG"), []byte("conteudo"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notas"), []byte("conteudo"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("conteudo"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("conteudo"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "pasta"), 0o755); err != nil {
		t.Fatalf("Erro ao criar a pasta: %v", err)
	}
	
	ignoreList := []string{"config.json"}
	got, err := Scan(dir, ignoreList, false, ClassificationConfig{})
	if err != nil {
		t.Fatalf("Scan retornou erro inesperado: %v", err)
	}

	

	if len(got) != 3 {
		t.Errorf("Esperava 3 arquivos validos, vieram: %d", len(got))
	}

	for _, file := range got {
		wantPath := filepath.Join(dir, file.Name)
		if file.FullPath != wantPath {
			t.Errorf("FullPath para %q = %q, esperado %q", file.Name, file.FullPath, wantPath)
		}

		var wantExt string
		switch file.Name {
		case "relatorio.pdf":
			wantExt = ".pdf"
		case "coisa.JPG":
			wantExt = ".jpg"
		case "notas":
			wantExt = ""
		default:
			t.Errorf("arquivo inesperado retornado: %q", file.Name)
			continue
		}

		if file.Extension != wantExt {
			t.Errorf("Extension para %q = %q, esperado %q", file.Name, file.Extension, wantExt)
		}

		if file.ModTime.IsZero() {
			t.Errorf("Arquivo %q sem data de modificação", file.Name)
		}

	}

}

func TestScan_IgnoreListCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manter.txt"), []byte("mantido"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lixo.tmp"), []byte("lixeira"), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "outro.LOG"), []byte(" "), 0o644); err != nil {
		t.Fatalf("Erro ao criar o arquivo: %v", err)
	}

	ignoreList := []string{"LIXO.tmp", "outro.log"}

	got, err := Scan(dir, ignoreList, false, ClassificationConfig{})
	if err != nil {
		t.Fatalf("Scan retornou erro inesperado: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Quantidade de arquivos lidos: %d. Esperado: 1", len(got))
	}
	if got[0].Name != "manter.txt" {
		t.Errorf("Nome do arquivo lido: %s. Esperado: manter.txt", got[0].Name)
	}

}

func TestInvalidDirectoryErros(t *testing.T) {
	got, err := Scan("", nil, false, ClassificationConfig{})
	if err == nil {
		t.Fatalf("Diretorio não vazio")
	}
	if len(got) != 0 {
		t.Errorf("Arquivos encontrados: %d. Esperado: 0", len(got))
	}

	dir := t.TempDir()

	missingDir := filepath.Join(dir, "não existe")

	got2, err := Scan(missingDir, nil, false, ClassificationConfig{})
	if err == nil {
		t.Fatalf("Diretório existente")
	}
	if len(got2) != 0 {
		t.Error("Há arquivos")
	}

}

func TestScan_NonRecursiveIgnoresSubdirs(t *testing.T){
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "testezinho.pdf"), []byte(""), 0o644); err!= nil{
		t.Fatalf("Erro ao criar arquivo para o teste: %v", err)
	}
	subDir := filepath.Join(dir, "subdir")

	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatalf("Erro ao criar subpastas para o teste: %v", err)
	}
	
	if err := os.WriteFile(filepath.Join(subDir, "outro_teste.txt"), []byte(""), 0o644); err != nil{
		t.Fatalf("Erro ao criar criar arquivo na subpasta: %v", err)
	}

	got, err := Scan(dir, nil, false, ClassificationConfig{})
	if err != nil {
		t.Errorf("Erro ao escanear o diretório: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Esperava 1 arquivo na raiz, mas vieram %d", len(got))
	}

	if got[0].Name != "testezinho.pdf"{
		t.Errorf("Nome do arquivo retornado: %s. Esperado: testezinho.pdf", got[0].Name)
	}


}

func TestScan_RecursiveFindsNestedFiles(t *testing.T){
	sub1 := t.TempDir()
	if err := os.WriteFile(filepath.Join(sub1, "a.txt"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao criar arquivo para o teste: %v",err)
	}

	sub2 := filepath.Join(sub1, "sub2")
	if err := os.Mkdir(sub2, 0o755); err != nil {
		t.Fatalf("Erro ao criar subpastas para o teste: %v", err)
	}

	if err := os.WriteFile(filepath.Join(sub2, "b.jpg"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao criar criar arquivo na subpasta: %v", err)
	}

	got, err := Scan(sub1, nil, true, ClassificationConfig{})
	if err != nil {
		t.Fatalf("Erro ao escanear o diretório: %v", err)
	}

	if len(got) != 2 {
		t.Errorf("Esperava 2 arquivos encontrados, mas foram encontrados: %d", len(got))
	}


	foundA := false
	foundB := false

	for _,file := range got {
		if file.Name == "a.txt" {
			foundA = true
		}
		if file.Name == "b.jpg" {
			foundB = true
		}
	}

	if !foundA || !foundB {
		t.Errorf("Arquivos esperados (a.txt, b.jpg) não foram encontrados corretamente: %+v", got)
	}

}

func TestScan_RecursiveSkipsHiddenAndIgnoredDirs (t *testing.T){
	dir := t.TempDir()
	var ignoreList []string
	
	pastaOculta := filepath.Join(dir, ".git")
	if err := os.Mkdir(pastaOculta, 0o755); err != nil{
		t.Fatalf("Erro ao criar a pasta: %v", err)
	}

	if err := os.WriteFile(filepath.Join(pastaOculta, "config"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo na pasta oculta: %v", err)
	} 

	outraPastaOculta := filepath.Join(dir, "node_modules")
	if err := os.Mkdir(outraPastaOculta, 0o755); err != nil{
		t.Fatalf("Erro ao criar a pasta: %v", err)
	}

	if err := os.WriteFile(filepath.Join(outraPastaOculta, "pacote.js"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo na pasta oculta: %v", err)
	}

	outraPastaOculta = filepath.Join(dir, "Backup")
	if err := os.Mkdir(outraPastaOculta, 0o755); err != nil{
		t.Fatalf("Erro ao criar a pasta: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outraPastaOculta, "foto.png"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo: %v",err)
	}

	if err := os.WriteFile(filepath.Join(dir, "valido.txt"), []byte("valido"), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo: %v", err)
	}


	
	ignoreList = append(ignoreList, "node_modules", "Backup")

	
	got , err := Scan(dir, ignoreList, true, ClassificationConfig{})
	if err != nil {
		t.Fatalf("Erro ao escanear a pasta: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Esperado 1 arquivos encontrados, retornaram %d", len(got))
	}

	if got[0].Name != "valido.txt" {
		t.Errorf("Arquivo retornado: %s. Esperado: valido.txt", got[0].Name)
	}


}

func TestScan_RecursivePreventsDateFolderLoop(t *testing.T){
	dir := t.TempDir()
	pastaDataRaiz := filepath.Join(dir, "2026-11", "Imagens")
	if err := os.MkdirAll(pastaDataRaiz, 0o755); err != nil {
		t.Fatalf("Erro ao criar as pastas: %v", err)
	}
	
	if err := os.WriteFile(filepath.Join(pastaDataRaiz, "foto.jpg"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo: %v", err)
	}

	pastaDataAninhada := filepath.Join(dir, "antigos", "2026-11")
	if err := os.MkdirAll(pastaDataAninhada, 0o755); err != nil{
		t.Fatalf("Erro ao criar as pastas: %v", err)
	} 

	if err := os.WriteFile(filepath.Join(pastaDataAninhada, "notas.txt"), []byte(""), 0o644); err != nil {
		t.Fatalf("Erro ao escrever o arquivo: %v", err)
	}

	got, err := Scan(dir, nil, true, ClassificationConfig{})
	if err != nil {
		t.Fatalf("Erro ao escanear o diretório: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Arquvios esperados: 1. econtrados: %d", len(got))
	}

	if got[0].Name != "notas.txt" {
		t.Errorf("Arquvio lido: %s. Esperado: notas.txt", got[0].Name)
	}
}

func TestResolveDateLayout(t *testing.T) {
	got := ResolveDateLayout("")
	want := "2006-01"
	if got != want {
		t.Errorf("ResolveDateLayout(\"\") = %q, esperado %q", got, want)
	}

	got = ResolveDateLayout("2006-01-02")
	want = "2006-01-02"
	if got != want {
		t.Errorf("ResolveDateLayout(\"2006-01-02\") = %q, esperado %q", got, want)
	}


}

func TestFormatDate(t *testing.T) {
	modTime := time.Date(2026, time.November, 15, 10, 30, 0, 0, time.UTC)

	got := FormatDate(modTime, "")
	want := "2026-11"
	if got != want {
		t.Errorf("FormatDate com layout vazio = %q, esperado %q", got, want)
	}

	got = FormatDate(modTime, "2006/01/02")
	want = "2026/11/15"
	if got != want {
		t.Errorf("FormatDate com layout customizado = %q, esperado %q", got, want)
	}
}

func TestResolveCategory(t *testing.T) {
	categories := map[string]string{
		".jpg": "Imagens",
		".pdf": "Documentos",
	}

	if got := ResolveCategory(".JPG", categories, "Outros"); got != "Imagens" {
		t.Errorf("ResolveCategory(\".JPG\") = %q, esperado \"Imagens\"", got)
	}

	if got := ResolveCategory(".txt", categories, "Textos"); got != "Textos" {
		t.Errorf("ResolveCategory(\".txt\") com padrão = %q, esperado \"Textos\"", got)
	}

	if got := ResolveCategory(".bin", categories, ""); got != "Outros" {
		t.Errorf("ResolveCategory(\".bin\") sem padrão = %q, esperado \"Outros\"", got)
	}

	if got := ResolveCategory("", categories, ""); got != "Outros" {
		t.Errorf("ResolveCategory sem extensão e sem padrão = %q, esperado \"Outros\"", got)
	}
}


func TestScan_PopulatesDateCategoryAndModTime(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "foto.JPG")
	if err := os.WriteFile(filePath, []byte("img"), 0o644); err != nil {
		t.Fatalf("Erro ao criar arquivo: %v", err)
	}

	fixedTime := time.Date(2026, time.December, 10, 14, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filePath, fixedTime, fixedTime); err != nil {
		t.Fatalf("Erro ao ajustar data de modificação: %v", err)
	}

	cfg := ClassificationConfig{
		DateLayout:       "2006-01",
		StandardCategory: "Outros",
		CategoryByExt: map[string]string{
			".jpg": "Imagens",
		},
	}

	got, err := Scan(dir, nil, false, cfg)
	if err != nil {
		t.Fatalf("Scan retornou erro inesperado: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Esperava 1 item, vieram %d", len(got))
	}

	item := got[0]
	if !item.ModTime.Equal(fixedTime) {
		t.Errorf("ModTime = %v, esperado %v", item.ModTime, fixedTime)
	}
	if item.Date != "2026-12" {
		t.Errorf("Date = %q, esperado \"2026-12\"", item.Date)
	}
	if item.Category != "Imagens" {
		t.Errorf("Category = %q, esperado \"Imagens\"", item.Category)
	}
}