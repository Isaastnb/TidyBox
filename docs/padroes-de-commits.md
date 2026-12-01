# Padrão de Commits e Branches — TidyBox

## 1. Estrutura de Branches

* **`main`:** Mantém apenas versões estáveis e sprints concluídas (via PR a partir da `developer`).
* **`developer`:** Branch de integração da v1, onde convergem as branches de tarefas antes de subir para a `main`.
* **Branches de trabalho (curtas):** Criadas a partir da `developer` para cada tarefa específica:
  * `docs/<nome-curto>` — ex: `docs/planejamento-v1`, `docs/readme`
  * `chore/<nome-curto>` — ex: `chore/setup-go`
  * `feat/<nome-curto>` — ex: `feat/config-loader`, `feat/conflict-resolver`
  * `fix/<nome-curto>` — ex: `fix/hidden-files-scan`
  * `test/<nome-curto>` — ex: `test/organizer-dry-run`

## 2. Padrão de Mensagens de Commit (Conventional Commits)

Formato recomendado:

```text
<tipo>(<escopo opcional>): <descrição curta no imperativo e em minúsculas>
```

### Tipos principais

* `feat`: Nova funcionalidade prevista nos requisitos (`feat(config): carrega e cria config.json padrao`).
* `fix`: Correção de bug ou comportamento incorreto (`fix(scanner): ignora diretorios de data na recursividade`).
* `test`: Adição ou ajuste de testes (`test(organizer): testa conflito de nomes com t.TempDir`).
* `docs`: Alterações em documentação (`docs(sprints): atualiza percentual da sprint 1`).
* `chore`: Configuração do repositório, `go.mod`, `.gitignore` ou ferramentas (`chore: inicializa modulo go e estrutura de pastas`).
* `refactor`: Refatoração de código sem alterar comportamento externo (`refactor(conflict): extrai geracao de sufixo incremental`).

### Boas práticas nos commits

* Faça commits pequenos e focados em uma única mudança lógica.
* Evite mensagens vagas como `"ajustes"`, `"wip"` ou `"arruma tudo"` em branches que vão para PR.
* Mantenha o código compilando (`go build ./...`) e os testes passando (`go test ./...`) ao fechar uma branch.