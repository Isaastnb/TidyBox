# TidyBox

Organizador automático de arquivos via linha de comando (CLI) escrito em Go.
Classifica e move arquivos soltos para a estrutura `Data/Categoria/arquivo` com base na data de modificação e na extensão configurada.

## Status do Projeto

🚧 **Em desenvolvimento — Sprint 1 (`v0.1.0`)**

## Estrutura do Projeto

- `cmd/tidybox/` — Ponto de entrada da CLI e parsing de flags
- `internal/config/` — Leitura e geração padrão do `config.json`
- `internal/scanner/` — Varredura de diretórios e filtros
- `internal/organizer/` — Resolução de conflitos e movimentação segura
- `internal/report/` — Sumário final da execução
- `docs/` — Requisitos, decisões técnicas, arquitetura e plano de sprints

## Como executar (em breve)

```bash
go run ./cmd/tidybox [diretorio] [--dry-run] [--recursive] [--config caminho/config.json]
```

---

### Checkpoint da Tarefa 1

Depois de criar esses arquivos e rodar `go mod tidy` para validar o módulo:

```bash
git add .gitignore README.md go.mod
git commit -m "chore: inicializa modulo go, estrutura de pacotes e README"
```
