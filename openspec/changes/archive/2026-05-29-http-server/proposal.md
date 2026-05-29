## Why

O `cmd/server/main.go` existe como placeholder de bootstrap, mas a aplicação ainda não inicializa nada: sem router, sem middleware de sessão, sem CSRF, sem graceful shutdown. Sem esse núcleo operacional, nenhum slice (auth, tasks) pode ser conectado e servido.

## What Changes

- `cmd/server/main.go` passa de placeholder para bootstrap real: carrega config, abre pool pgx, monta router chi com middleware, inicia servidor HTTP com graceful shutdown
- `internal/platform/config/config.go` implementado: lê variáveis de ambiente necessárias (`DATABASE_URL`, `PORT`, `SESSION_SECRET`, `ENV`)
- `internal/platform/database/database.go` implementado: abre e valida pool de conexões pgx v5
- `internal/platform/web/web.go` implementado: helpers de resposta HTTP (render de erro, redirect HTMX)
- As rotas dos slices `auth` e `tasks` são registradas no router, mas seus handlers permanecem stubs

## Capabilities

### New Capabilities

- `http-bootstrap`: servidor HTTP inicializável com config via env, pool pgx, router chi, middleware de sessão + CSRF e graceful shutdown

### Modified Capabilities

- `project-skeleton`: o `main.go` deixa de ser stub e passa a orquestrar o bootstrap real

## Impact

- `cmd/server/main.go`: reescrito
- `internal/platform/config/config.go`: implementado
- `internal/platform/database/database.go`: implementado
- `internal/platform/web/web.go`: implementado (helpers básicos)
- Dependências adicionais: `golang.org/x/crypto` (argon2id, já no ecosistema pgx indiretamente), nenhuma nova dependência de roteamento
