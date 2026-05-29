## Context

O scaffolding criou `cmd/server/main.go` com comentários de placeholder e os pacotes `platform/config`, `platform/database` e `platform/web` como stubs vazios. A aplicação não inicia, não tem router, não carrega configuração e não fecha conexões. Este design especifica como preencher esse bootstrap de forma coerente com as decisões do `docs/DESIGN.md`.

## Goals / Non-Goals

**Goals:**
- Implementar config via env vars com valores padrão sensatos
- Abrir e validar pool pgx na inicialização; fechar no shutdown
- Montar router chi com middleware de sessão e CSRF
- Registrar grupos de rotas `/auth` e `/tasks` (handlers permanecem stubs)
- Graceful shutdown com `context` e `os.Signal`
- Helpers HTTP mínimos em `platform/web` (render error, HX-Redirect)

**Non-Goals:**
- Implementar handlers reais de auth ou tasks
- Configurar TLS (termina no proxy)
- Migrations runner (change separada)
- Observabilidade além de `log/slog` básico

## Decisions

### Decision 1: Config via env vars com struct tipada

`platform/config` expõe uma `struct Config` populada por `os.Getenv` com defaults. Sem biblioteca externa (não é necessária para esta escala). A `Config` é passada explicitamente para quem precisa — sem global mutable.

Alternativa descartada: `godotenv` / Viper — overhead desnecessário para uma aplicação de referência sem múltiplos ambientes complexos.

### Decision 2: Pool pgx inicializado e validado no boot

`database.New(ctx, dsn)` chama `pgxpool.New` + `pool.Ping`. Se o Ping falhar, o servidor não sobe (`log.Fatal`). Fail-fast na inicialização é preferível a erros silenciosos em runtime.

### Decision 3: Router chi com middleware em camadas

```
chi.NewRouter()
  middleware.RealIP
  middleware.Logger (slog)
  middleware.Recoverer
  session.Middleware   ← resolve user_id do cookie
  csrf.Middleware      ← valida token em POST/PATCH
  /auth  → auth.RegisterRoutes(r, authHandler)
  /tasks → tasks.RegisterRoutes(r, tasksHandler) [requer sessão]
```

Os slices registram suas próprias rotas via função `RegisterRoutes` — desacoplado do main.

### Decision 4: Graceful shutdown via context + signal

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
// server.Shutdown(ctx) no goroutine listener
```

Timeout de shutdown: 10s (configurável via env `SHUTDOWN_TIMEOUT`).

### Decision 5: HX-Redirect helper em platform/web

Sessão expirada em request HTMX deve redirecionar a página inteira (não injetar login em fragmento). `web.HTMXRedirect(w, "/login")` seta o header `HX-Redirect` e retorna 200 — padrão HTMX para navegação full-page a partir de fragmento.

## Risks / Trade-offs

- **CSRF + HTMX**: o token precisa estar no header `X-CSRF-Token` em cada request HTMX. A view base deve injetá-lo via meta tag + script. Se esquecer, todos os POST falham com 403. Mitigação: teste de integração que valida o fluxo completo.
- **Pool sem réplica**: única instância pgx. Se o banco cair, a app cai. Aceitável para a escala definida (D6).
- **Stubs de handler**: registrar rotas com handlers stub significa que o servidor sobe mas retorna 501/placeholder. Isso é intencional — a change foca no bootstrap, não nos slices.
