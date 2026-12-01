# Requisitos — TidyBox (Organizador Automático de Arquivos CLI)

## 1. Visão Geral

O **TidyBox** é uma ferramenta de linha de comando (CLI) que varre um diretório alvo (como `Downloads`) e organiza os arquivos em subpastas no formato `<Data>/<Categoria>/<arquivo>`, evitando sobrescritas, respeitando configurações externas e apresentando um resumo ao final.

## 2. Escopo da v1

* **Estrutura de destino:** `<diretorio_alvo>/<Data>/<Categoria>/<arquivo>` (ex: `~/Downloads/2026-11/Imagens/foto.jpg`).
* **Recursividade:** Suporte opcional para varrer subpastas existentes.
* **Configuração externa:** Suporte a um arquivo `config.json` desde a primeira versão.
* **Simulação:** Suporte ao modo `--dry-run`.

## 3. Requisitos Funcionais (RF)

* **RF01 — Entrada pela Linha de Comando:**
  * Aceitar o caminho do diretório alvo como argumento posicional (padrão: diretório atual `.`).
  * Aceitar a flag `--dry-run` para simular a organização sem mover ou criar arquivos/pastas de fato.
  * Aceitar a flag `--recursive` para varrer também subpastas existentes dentro do diretório alvo.
  * Aceitar flag opcional para caminho do arquivo de configuração (ex: `--config`).
* **RF02 — Configuração via `config.json`:**
  * Carregar regras a partir de um arquivo `config.json`, contendo ao menos:
    * Mapeamento de extensões para categorias (ex: `.jpg`, `.jpeg`, `.png` $\rightarrow$ `Imagens`; `.pdf`, `.docx` $\rightarrow$ `Documentos`).
    * Categoria padrão para extensões não mapeadas (ex: `Outros`).
    * Formato da pasta de data (ex: `2006-01` no padrão de referência do Go).
    * Lista de nomes/caminhos de arquivos e pastas a serem ignorados.
  * Caso o `config.json` não exista, utilizar valores padrão embutidos e criar um arquivo inicial padrão.
* **RF03 — Varredura e Recursividade:**
  * Listar os arquivos presentes no diretório alvo.
  * Quando `--recursive` estiver habilitado, percorrer subpastas existentes, evitando entrar nas pastas de data criadas na raiz pelo TidyBox para não reprocessar arquivos já organizados.
* **RF04 — Classificação por Data e Extensão:**
  * Determinar a pasta `Data` a partir da data de modificação do arquivo conforme o formato configurado.
  * Normalizar a extensão do arquivo para minúsculas (ex: `.JPG` $\rightarrow$ `.jpg`) e consultar o mapeamento para definir a pasta `Categoria` (ou a categoria padrão).
* **RF05 — Movimentação Segura sem Sobrescrita:**
  * Criar as pastas `<Data>/<Categoria>` sob demanda quando houver arquivos para elas.
  * Mover o arquivo para o destino sem sobrescrever arquivos existentes com o mesmo nome.
  * Em caso de conflito de nome, aplicar um sufixo incremental (ex: `relatorio.pdf` $\rightarrow$ `relatorio_1.pdf`, `relatorio_2.pdf`).
* **RF06 — Relatório de Execução:**
  * Exibir ao final um resumo contendo:
    * Total de arquivos processados/movidos (ou simulados no modo `--dry-run`).
    * Quantidade de arquivos por categoria.
    * Quantidade de arquivos ignorados.
    * Lista/contagem de erros encontrados durante a execução.

## 4. Requisitos Não Funcionais (RNF)

* **RNF01 — Portabilidade entre Sistemas Operacionais:**
  * Manipular caminhos e datas usando recursos nativos e portáveis da linguagem escolhida, funcionando em Linux, macOS e Windows.
* **RNF02 — Resiliência a Erros:**
  * Falhas isoladas (como falta de permissão ou arquivo bloqueado por outro processo) não devem encerrar o programa abruptamente; o erro deve ser registrado e a execução deve continuar nos demais arquivos.
* **RNF03 — Ignorar Arquivos Ocultos e do Sistema:**
  * Ignorar arquivos e diretórios ocultos (ex: iniciados por `.`) e itens listados na configuração de ignorados.

## 5. Regras de Negócio

* **RN01 — Centralização na Raiz do Alvo:** Mesmo quando `--recursive` encontrar um arquivo dentro de uma subpasta (ex: `Downloads/antigos/foto.jpg`), o destino final deve ficar na raiz do diretório alvo (`Downloads/2026-11/Imagens/foto.jpg`).
* **RN02 — Previsão de Conflito no `--dry-run`:** Ao simular a movimentação, o TidyBox deve considerar conflitos de nome já existentes no destino para mostrar o nome final que seria adotado.

## 6. Fora do Escopo da v1 (Candidatos a Versões Futuras)

* Desfazer/reverter (`undo`) uma organização já executada.
* Filtros avançados por tamanho mínimo/máximo de arquivo ou intervalo de datas.
* Remoção automática de subpastas vazias após mover arquivos.
* Interface gráfica (GUI) ou execução contínua em segundo plano (daemon/watcher).