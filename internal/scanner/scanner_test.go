package scanner

import (
	"os"
	"path/filepath"
	"testing"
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
	got, err := Scan(dir, ignoreList, false, "2006-01")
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

	got, err := Scan(dir, ignoreList, false, "2006-01")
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
	got, err := Scan("", nil, false, "2006-01")
	if err == nil {
		t.Fatalf("Diretorio não vazio")
	}
	if len(got) != 0 {
		t.Errorf("Arquivos encontrados: %d. Esperado: 0", len(got))
	}

	dir := t.TempDir()

	missingDir := filepath.Join(dir, "não existe")

	got2, err := Scan(missingDir, nil, false, "2006-01")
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

	got, err := Scan(dir, nil, false, "2006-01")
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

	got, err := Scan(sub1, nil, true, "2006-01")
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