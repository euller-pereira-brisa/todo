# project-skeleton Specification

## Purpose
TBD - created by archiving change go-project-scaffolding. Update Purpose after archive.
## Requirements
### Requirement: Módulo Go válido

O projeto MUST ter um módulo Go declarado com as dependências principais, permitindo `go build ./...` sem erros.

#### Scenario: Build limpo

- **WHEN** o desenvolvedor executa `go build ./...` na raiz do projeto
- **THEN** o comando conclui sem erros de compilação
- **AND** nenhum import está faltando

---

### Requirement: Estrutura de pastas alinhada ao design

As pastas SHALL refletir exatamente a arquitetura de vertical slices definida em `docs/DESIGN.md §4`.

#### Scenario: Pastas dos slices existem

- **WHEN** o desenvolvedor navega o projeto
- **THEN** existem as pastas `internal/auth/`, `internal/tasks/` e `internal/platform/{config,database,session,web}/`
- **AND** cada pasta contém ao menos um arquivo `.go` com o `package` correto

#### Scenario: Pasta de migrations existe

- **WHEN** o desenvolvedor procura onde criar migrations SQL
- **THEN** existe a pasta `migrations/` na raiz do projeto

---

### Requirement: Entry point de bootstrap

O `cmd/server/main.go` MUST orquestrar o bootstrap completo: carregar config, abrir pool de banco, montar router com middleware e iniciar servidor com graceful shutdown — não mais apenas comentários de placeholder.

#### Scenario: main.go compilável

- **WHEN** o desenvolvedor executa `go build ./cmd/server/`
- **THEN** o binário é gerado sem erros
- **AND** ao executar o binário, o servidor inicia e loga a porta em uso

