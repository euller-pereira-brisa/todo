# Design: Go Project Scaffolding

## Context

O projeto tem documentação arquitetural completa (`docs/DESIGN.md`) mas nenhum arquivo Go. O scaffolding precisa traduzir a estrutura definida no design em um módulo compilável, sem antecipar lógica de negócio.

## Goals / Non-Goals

**Goals:**
- Criar `go.mod` com módulo e dependências principais declaradas
- Criar `cmd/server/main.go` compilável com placeholders de bootstrap
- Criar todas as pastas de `internal/` com arquivos stub (apenas declaração de `package`)
- Criar pasta `migrations/` vazia

**Non-Goals:**
- Implementar qualquer lógica real (auth, tasks, HTTP handlers, DB)
- Configurar o servidor HTTP além de um placeholder
- Criar testes (não há lógica para testar)

## Decisions

### Decision 1: Nome do módulo Go

Usar `github.com/eullerpereira/todo` como module path — convenção padrão Go para projetos pessoais/referência.

### Decision 2: Dependências a declarar no go.mod

Declarar apenas o que o design define explicitamente:
- `github.com/jackc/pgx/v5` — driver PostgreSQL (D2)
- `github.com/go-chi/chi/v5` — roteador HTTP leve (implícito no design de rotas §7)
- `github.com/a-h/templ` — templates server-side (D1)

Outras dependências (argon2id, etc.) são adicionadas quando o slice relevante for implementado.

### Decision 3: Stubs mínimos

Cada arquivo stub contém apenas a declaração `package <nome>` — nenhuma função ou tipo. Isso evita antecipar interfaces que o design ainda não fixou e mantém o build limpo sem lógica falsa.

### Decision 4: main.go com comentários de intenção

O `main.go` conterá comentários `// TODO:` marcando onde cada responsabilidade de bootstrap será implementada (config, db pool, router, graceful shutdown). Isso documenta a intenção sem inventar implementação.
