# Spec: project-skeleton

## ADDED Requirements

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

O ponto de entrada da aplicação MUST existir e compilar.

#### Scenario: main.go compilável

- **WHEN** o desenvolvedor executa `go build ./cmd/server/`
- **THEN** o binário é gerado sem erros
- **AND** o `main.go` demonstra a intenção de bootstrap (comentários de placeholder para: config, db pool, router, graceful shutdown)
