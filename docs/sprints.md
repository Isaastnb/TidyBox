# Planejamento de Sprints, Progresso e Débito Técnico — TidyBox

## 1. Modelo de Trabalho (Scrum + XP em Dupla)

- **Ritmo sugerido:** Sprints curtas (meta de **3 a 4 dias** ou **2 a 4 sessões de código** por Sprint), fechando um incremento testado e abrindo PR da `developer` para a `main`.
- **Práticas XP:** Passos pequenos (`Baby Steps`), testes com `t.TempDir()`, código simples (`YAGNI`) e commits frequentes com testes passando.

## 2. Definition of Done (DoD)

Uma tarefa só é considerada concluída quando:
1. Compila sem erros (`go build ./...`).
2. Passa nos testes automatizados (`go test ./...`).
3. Não introduz débito técnico sem registro explícito abaixo.
4. Atualiza a documentação relevante se houver mudança de regra ou flag.

## 3. Visão Geral das Sprints (v1)

| Sprint | Foco Principal | % Implementado | Status de Débito Técnico |
| :--- | :--- | :---: | :--- |
| **Sprint 1** (`v0.1.0`) | Setup, `internal/scanner` base e `internal/config` | `100%` | Sem débito técnico registrado |
| **Sprint 2** (`v0.2.0`) | Evolução do scanner (`--recursive`, anti-loop) e classificação | `100%` | Sem débito técnico registrado |
| **Sprint 3** (`v0.3.0`) | Conflitos de nome, movimentação e `--dry-run` | `100%` | Sem débito técnico registrado |
| **Sprint 4** (`v1.0.0`) | CLI (`main.go`), relatório (`report`) e fechamento v1 | `0%` | Sem débito técnico registrado |

> **Progresso total da v1:** `75%` (9 de 12 itens macro concluídos).
| **Sprint 3** (`v0.3.0`) | Conflitos de nome, movimentação e `--dry-run` | `0%` | Sem débito técnico registrado |
| **Sprint 4** (`v1.0.0`) | CLI (`main.go`), relatório (`report`) e fechamento v1 | `0%` | Sem débito técnico registrado |

> **Progresso total da v1:** `50%` (6 de 12 itens macro concluídos).

## 4. Detalhamento por Sprint

### Sprint 1 — Fundação, Scanner Base e Configuração (`100%` concluído)
- **Objetivo:** Estruturar o repositório, concluir a varredura base em `internal/scanner` e implementar o carregamento/normalização do `config.json`.
- **Checklist:**
  - [x] Criar `.gitignore`, `go.mod` e estrutura de diretórios.
  - [x] Implementar `internal/scanner` base e testes unitários (`96.2%` de cobertura).
  - [x] Implementar `internal/config` e testes unitários em `internal/config/config_test.go` (`89.8%` de cobertura).
- **Débito Técnico da Sprint 1:** *Nenhum no momento.*

### Sprint 2 — Evolução do Scanner e Classificação (`100%` concluído)
- **Objetivo:** Evoluir o scanner (`--recursive` e prevenção de loop em pastas de data) e determinar `<Data>` e `<Categoria>`.
- **Checklist:**
  - [x] Adicionar suporte a `--recursive` e prevenção de loop em pastas de data no `internal/scanner`.
  - [x] Implementar classificação por data de modificação e categoria a partir da extensão normalizada.
  - [x] Expandir testes unitários em `internal/scanner/scanner_test.go`.
- **Débito Técnico da Sprint 2:** *Nenhum no momento.*

### Sprint 3 — Conflitos, Movimentação e `--dry-run` (`100%` concluído)
- **Objetivo:** Mover arquivos sem sobrescrever, resolver colisões e suportar `--dry-run` com isolamento de erros.
- **Checklist:**
  - [x] Implementar `internal/organizer/conflict.go` (`nome_1.ext`, `nome_2.ext`, incluindo simulação `--dry-run`).
  - [x] Implementar `internal/organizer/organizer.go` (criação sob demanda, movimentação e tratamento de erros).
  - [x] Criar testes com `t.TempDir()` em `internal/organizer/organizer_test.go`.
- **Débito Técnico da Sprint 3:** *Nenhum no momento.*

### Sprint 4 — CLI, Relatório e Release v1.0.0 (`0%` concluído)
- **Objetivo:** Integrar tudo na CLI, exibir o relatório final e fechar a v1.
- **Checklist:**
  - [ ] Implementar `internal/report` e testes em `internal/report/report_test.go`.
  - [ ] Implementar `cmd/tidybox/main.go` com flags (`--dry-run`, `--recursive`, `--config`) e diretório alvo.
  - [ ] Atualizar `README.md`, validar fluxo ponta a ponta e fazer merge `developer` -> `main` (`v1.0.0`).
- **Débito Técnico da Sprint 4:** *Nenhum no momento.*

## 5. Registro de Débito Técnico (TD — Technical Debt)

Use esta tabela ao final de cada Sprint para registrar qualquer atalho assumido conscientemente, seu impacto e quando será pago:

| ID | Sprint de Origem | Descrição do Débito Técnico | Impacto | Sprint Alvo para Resolver |
| :--- | :--- | :--- | :--- | :--- |
| *Nenhum* | — | *Nenhum débito técnico aberto até agora.* | — | — |
