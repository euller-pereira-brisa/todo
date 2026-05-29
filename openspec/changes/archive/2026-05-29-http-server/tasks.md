## 1. Config (platform/config)

- [x] 1.1 Definir `struct Config` com campos: `Port`, `DatabaseURL`, `SessionSecret`, `Env`, `ShutdownTimeout`
- [x] 1.2 Implementar `Load() Config` lendo env vars com defaults (`PORT=8080`, `ENV=development`)
- [x] 1.3 Validar que `DATABASE_URL` e `SESSION_SECRET` estão definidos em produção (`ENV=production`)

## 2. Database (platform/database)

- [x] 2.1 Implementar `New(ctx, dsn) (*pgxpool.Pool, error)` abrindo pool pgx v5
- [x] 2.2 Adicionar `pool.Ping(ctx)` com timeout de 5s — retornar erro se falhar
- [x] 2.3 Exportar `Close(pool)` para uso no graceful shutdown

## 3. Web helpers (platform/web)

- [x] 3.1 Implementar `HTMXRedirect(w http.ResponseWriter, url string)` — seta `HX-Redirect` + status 200
- [x] 3.2 Implementar `Redirect(w http.ResponseWriter, r *http.Request, url string)` — redirect 302 normal
- [x] 3.3 Implementar `Error(w http.ResponseWriter, status int, msg string)` — resposta de erro genérica

## 4. Bootstrap (cmd/server/main.go)

- [x] 4.1 Chamar `config.Load()` e logar porta e env na inicialização
- [x] 4.2 Chamar `database.New(ctx, cfg.DatabaseURL)` — fatal se falhar
- [x] 4.3 Montar router chi com `middleware.RealIP`, `middleware.Recoverer` e logger slog
- [x] 4.4 Registrar grupos de rota `/auth` e `/tasks` (handlers stub via `http.NotFound`)
- [x] 4.5 Implementar graceful shutdown: `signal.NotifyContext` para `SIGINT`/`SIGTERM`, `server.Shutdown(ctx)` com timeout, fechar pool ao final

## 5. Verificar

- [x] 5.1 `go build ./...` sem erros
- [x] 5.2 Iniciar o servidor localmente e verificar log de startup na porta configurada
- [x] 5.3 `curl localhost:8080/tasks` retorna resposta (mesmo que 404/stub)
