# Proposal: Go Project Scaffolding

## Why

O projeto tem design e documentação completos em `docs/DESIGN.md`, mas nenhuma estrutura de código. Sem o módulo Go, as pastas dos slices e os arquivos-esqueleto, nenhum código pode ser escrito ou compilado.

## What Changes

- `go.mod` declarado com o módulo e as dependências principais (pgx v5, chi, templ)
- `cmd/server/main.go` com estrutura de bootstrap (sem lógica real ainda)
- Estrutura de pastas `internal/platform/*`, `internal/auth/`, `internal/tasks/`
- Arquivos `.go` stub em cada slice para o módulo compilar
- Pasta `migrations/` pronta para receber as migrations SQL

## Capabilities

### New Capabilities

- `project-skeleton`: estrutura de pastas e módulo Go navegável e compilável que serve de base para todas as implementações futuras

## Impact

- `go.mod`: novo
- `cmd/server/main.go`: novo
- `internal/platform/config/config.go`: novo (stub)
- `internal/platform/database/database.go`: novo (stub)
- `internal/platform/session/session.go`: novo (stub)
- `internal/platform/web/web.go`: novo (stub)
- `internal/auth/handler.go`, `service.go`, `store.go`, `identity.go`: novos (stubs)
- `internal/tasks/handler.go`, `service.go`, `store.go`, `state.go`, `task.go`: novos (stubs)
- `migrations/`: nova pasta (vazia)
