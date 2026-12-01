# Tecnologias e Stack — TidyBox

## 1. Visão Geral

Para a **v1 do TidyBox**, utilizamos **Go (Golang) 1.22+** apoiado **exclusivamente na biblioteca padrão (Standard Library)**, sem frameworks ou dependências externas.

### Por que sem frameworks externos na v1?

* **Zero dependências:** Facilita a compilação para binário único (Linux, macOS, Windows) e evita quebras por atualizações de terceiros.
* **Biblioteca padrão completa para CLI:** O Go já cobre argumentos de linha de comando, caminhos portáveis, leitura de JSON e testes unitários/de integração.
* **Aprendizado dos fundamentos:** Trabalhar direto com a biblioteca padrão evidencia como o sistema operacional lida com permissões, metadados (`os.FileInfo`), caminhos e erros de I/O.

## 2. Stack Definida

| Camada / Responsabilidade | Tecnologia / Pacote | Finalidade no TidyBox |
| :--- | :--- | :--- |
| **Linguagem & Runtime** | Go 1.22+ | Tipagem estática, compilação para binário nativo e execução rápida. |
| **CLI & Flags** | `flag` + `os` | Leitura do diretório alvo, `--dry-run`, `--recursive`, `--config` e códigos de saída. |
| **Sistema de Arquivos** | `os` + `io/fs` | Travessia com `filepath.WalkDir`, data de modificação (`ModTime()`) e movimentação (`os.Rename`). |
| **Caminhos Portáveis** | `path/filepath` | Separação/junção de caminhos entre SOs e extração de extensões (`filepath.Ext`). |
| **Configuração JSON** | `encoding/json` | Desserialização e serialização do `config.json` em *structs* tipadas. |
| **Datas e Tempo** | `time` | Formatação da pasta de data a partir do `ModTime()` do arquivo. |
| **Testes Automatizados** | `testing` + `t.TempDir()` | Testes isolados em diretórios temporários gerenciados pelo próprio Go. |
| **Controle de Versão** | Git + GitHub | Fluxo com `main`, `developer`, branches curtas e tags de release. |

## 3. Evolução Futura da Stack (Fora da v1)

* **CLI avançada:** Avaliar bibliotecas como `cobra` apenas se surgirem múltiplos subcomandos (`undo`, `watch`, `config`).
* **Testes / Asserções:** Manter `testing` nativo na v1; reavaliar apenas se a suíte crescer muito.