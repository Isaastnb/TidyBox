# Arquitetura — TidyBox

## 1. Princípios Arquiteturais

* **Separação entre CLI e Regra de Negócio:** O pacote `cmd/tidybox` cuida apenas da interface de linha de comando e orquestração; toda a lógica fica em `internal/`.
* **Caminhos Portáveis:** Todo caminho de arquivo e diretório é manipulado via `path/filepath` e `os`, nunca concatenando `/` ou `\` manualmente.
* **Efeitos Colaterais Isolados:** Falhas ao ler/mover um arquivo específico são registradas no resultado da execução sem interromper o processamento dos demais arquivos.
* **Previsibilidade no `--dry-run`:** O cálculo do caminho final e da resolução de conflitos ocorre antes da operação de mover; no modo `--dry-run`, nenhuma pasta é criada e nenhum arquivo é movido no disco.

## 2. Estrutura de Diretórios e Pacotes

```text
tidybox/
├── cmd/
│   └── tidybox/
│       └── main.go              # Ponto de entrada: parsing de flags, carregamento de config e execução
├── internal/
│   ├── config/
│   │   ├── config.go            # Structs do config.json, defaults e leitura/criação do arquivo
│   │   └── config_test.go       # Testes do carregamento, defaults e erros de JSON
│   ├── scanner/
│   │   ├── scanner.go           # Varredura (--recursive), ignorados, ocultos e classificação
│   │   └── scanner_test.go      # Testes de varredura, exclusões e classificação
│   ├── organizer/
│   │   ├── conflict.go          # Resolução de nomes duplicados (nome_1.ext, nome_2.ext)
│   │   ├── organizer.go         # Criação de pastas sob demanda, --dry-run e movimentação
│   │   └── organizer_test.go    # Testes com t.TempDir() para movimentação, conflitos e erros
│   └── report/
│       ├── report.go            # Agregação de métricas e formatação do resumo no terminal
│       └── report_test.go       # Testes do resumo e contabilização
├── docs/
│   ├── requisitos.md            # Requisitos funcionais, não funcionais e regras de negócio
│   ├── tecnologias.md           # Stack e decisões de ferramentas
│   ├── arquitetura.md           # Este documento
│   ├── sprints.md               # Planejamento das sprints, % concluído e débito técnico
│   └── padrao-commits.md        # Convenção de mensagens de commit e branches
├── .gitignore
├── go.mod
└── README.md
```

## 3. Fluxo de Execução (Pipeline da v1)

1. **`main.go`:** Lê argumentos e flags (`--dry-run`, `--recursive`, `--config` e diretório alvo).
2. **`internal/config`:** Carrega o `config.json` (ou cria/usa o padrão se não existir).
3. **`internal/scanner`:** Percorre o diretório alvo respeitando `--recursive`, arquivos/pastas ocultos, lista `ignore` e pastas de data já existentes na raiz do alvo (`RN01` e `RNF03`). Para cada arquivo elegível, calcula `<Data>` e `<Categoria>`.
4. **`internal/organizer`:** Resolve eventual conflito de nome no destino (`RN02`). Se não for `--dry-run`, cria `<alvo>/<Data>/<Categoria>` sob demanda e move o arquivo (`RF05`, `RNF02`).
5. **`internal/report`:** Consolida movidos/simulados por categoria, ignorados e erros, exibindo o resumo final (`RF06`).

## 4. Casos de Borda Previstos

* **Loop de recursividade (`RF03`):** Ao rodar com `--recursive`, o scanner não deve descer em diretórios de data já gerados na raiz do diretório alvo (ex: `2026-11`).
* **Conflitos encadeados (`RF05` / `RN02`):** Se `foto.jpg` e `foto_1.jpg` já existem no destino, o próximo deve virar `foto_2.jpg`. No `--dry-run`, simulações consecutivas também devem considerar os nomes já previstos na execução.
* **Movimentação entre partições (`EXDEV`):** Caso `os.Rename` falhe por origem e destino estarem em discos/partições diferentes, prever fallback de cópia + remoção.