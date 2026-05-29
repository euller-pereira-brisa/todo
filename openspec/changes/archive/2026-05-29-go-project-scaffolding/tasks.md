# Tasks: Go Project Scaffolding

## 1. Módulo Go

- [x] 1.1 Criar `go.mod` com module `github.com/eullerpereira/todo` e Go 1.25
- [x] 1.2 Adicionar dependências: `pgx/v5`, `chi/v5`, `templ`
- [x] 1.3 Executar `go mod tidy` para gerar `go.sum`

## 2. Entry point

- [x] 2.1 Criar `cmd/server/main.go` com `package main` e placeholders de bootstrap comentados

## 3. Platform (cross-cutting)

- [x] 3.1 Criar `internal/platform/config/config.go` (stub `package config`)
- [x] 3.2 Criar `internal/platform/database/database.go` (stub `package database`)
- [x] 3.3 Criar `internal/platform/session/session.go` (stub `package session`)
- [x] 3.4 Criar `internal/platform/web/web.go` (stub `package web`)

## 4. Slice: auth

- [x] 4.1 Criar `internal/auth/handler.go` (stub `package auth`)
- [x] 4.2 Criar `internal/auth/service.go` (stub `package auth`)
- [x] 4.3 Criar `internal/auth/store.go` (stub `package auth`)
- [x] 4.4 Criar `internal/auth/identity.go` (stub `package auth`)

## 5. Slice: tasks

- [x] 5.1 Criar `internal/tasks/handler.go` (stub `package tasks`)
- [x] 5.2 Criar `internal/tasks/service.go` (stub `package tasks`)
- [x] 5.3 Criar `internal/tasks/store.go` (stub `package tasks`)
- [x] 5.4 Criar `internal/tasks/state.go` (stub `package tasks`)
- [x] 5.5 Criar `internal/tasks/task.go` (stub `package tasks`)

## 6. Migrations

- [x] 6.1 Criar pasta `migrations/` com `.gitkeep`

## 7. Verificar

- [x] 7.1 Executar `go build ./...` — deve compilar sem erros
