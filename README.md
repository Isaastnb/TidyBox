# TidyBox

Organizador de arquivos pela linha de comando, escrito em Go. A v1.0.0 implementa varredura, classificação por data de modificação e extensão, movimentação com resolução de conflitos e resumo da execução. A integração final da release em `main` ainda depende de revisão.

## Requisitos

- Go 1.27.3 ou superior.

## Instalar

Na raiz do repositório, rode o instalador:

```bash
./scripts/install.sh
```

O script compila a CLI e instala o executável em `~/.local/bin/tidybox`. Não altera arquivos de configuração do shell. Se `~/.local/bin` não estiver no `PATH`, adicione-o à sessão atual com:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Para instalar em outro diretório, defina `TIDYBOX_INSTALL_DIR`:

```bash
TIDYBOX_INSTALL_DIR="$HOME/bin" ./scripts/install.sh
```

Depois, o comando pode ser usado de qualquer diretório:

```bash
tidybox --help
tidybox --dry-run ~/Downloads
tidybox ~/Downloads
```

O último comando move os arquivos; confira primeiro o resultado com `--dry-run`.

## Compilar e executar

Na raiz do repositório, compile o executável:

```bash
go build -o tidybox ./cmd/tidybox
```

O diretório-alvo é opcional e, quando omitido, usa o diretório atual (`.`). Por padrão, a CLI varre apenas os arquivos diretamente nele.

```bash
# Recomenda-se conferir o que será organizado antes de mover arquivos
./tidybox --dry-run ~/Downloads

# Executa a organização
./tidybox ~/Downloads
```

As opções devem vir antes do diretório-alvo:

| Opção | Comportamento |
| --- | --- |
| `--dry-run` | Mostra o resultado previsto sem criar pastas nem mover arquivos. |
| `--recursive` | Inclui arquivos em subdiretórios na varredura. |
| `--config caminho/config.json` | Usa o arquivo de configuração indicado. O padrão é `config.json`. |

Também é possível executar sem compilar:

```bash
go run ./cmd/tidybox --dry-run --recursive ~/Downloads
```

Se o arquivo indicado por `--config` ainda não existir, o TidyBox cria nele a configuração padrão. Erros de configuração ou varredura são escritos em `stderr` e encerram a execução com código diferente de zero. Falhas individuais são incluídas no relatório; os demais itens continuam sendo processados.

## Configuração

Exemplo de `config.json`:

```json
{
  "date_format": "2006-01",
  "default_category": "Outros",
  "extensions": {
    ".pdf": "Documentos",
    ".txt": "Documentos",
    ".jpg": "Imagens",
    ".png": "Imagens",
    ".mp4": "Vídeos"
  },
  "ignored": [
    ".git",
    "node_modules"
  ]
}
```

- `date_format` usa os layouts de data do Go. `"2006-01"` gera pastas como `2026-12`, com base na data de modificação do arquivo.
- `default_category` é usada quando a extensão não tem uma categoria específica.
- `extensions` associa extensões a categorias; as extensões são normalizadas sem diferenciar maiúsculas de minúsculas.
- `ignored` lista nomes de arquivos ou diretórios que a varredura deve ignorar. Arquivos e diretórios ocultos (nomes iniciados por `.`) também não são varridos.

## Destinos e simulação

Os arquivos são organizados no formato `<diretório-alvo>/<data>/<categoria>/<arquivo>`. Por exemplo, um PDF modificado em dezembro de 2026 pode ir para:

```text
~/Downloads/2026-12/Documentos/relatorio.pdf
```

Use `--dry-run` para conferir a simulação antes da execução real:

```bash
./tidybox --dry-run --config ./config.json ~/Downloads
```

A simulação exibe o resumo dos itens que seriam organizados, sem criar as pastas nem alterar os arquivos de origem. Quando já existe um arquivo com o mesmo nome no destino, o TidyBox escolhe um nome com sufixo numérico em vez de sobrescrevê-lo.

## Estrutura do projeto

- `cmd/tidybox/` — ponto de entrada, flags e testes de integração da CLI
- `internal/config/` — leitura e geração da configuração padrão
- `internal/scanner/` — varredura e classificação
- `internal/organizer/` — resolução de conflitos e movimentação
- `internal/report/` — resumo dos resultados
- `docs/` — requisitos, decisões técnicas, arquitetura e sprints

## Verificações

```bash
go test ./...
go build ./...
```
