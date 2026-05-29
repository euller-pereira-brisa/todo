# To-Do App — Documento de Design

> Status: **Design validado** (pré-implementação)
> Data: 2026-05-29
> Natureza: **Referência arquitetural** — qualidade de design > volume de features.

---

## 1. Understanding Summary

- **O quê:** Um To-Do App como referência arquitetural — **Go full-stack** (HTMX + templ), **PostgreSQL**, server-rendered (sem SPA), multiusuário.
- **Por quê:** Demonstrar arquitetura robusta com máquina de estados clara, transições validadas e persistência limpa.
- **Para quem:** Múltiplos usuários autenticados, cada um com tarefas isoladas por dono.
- **Núcleo de domínio:** Ciclo de vida da tarefa `pending → in_progress → done → archived`, com transições explicitamente validadas no backend.
- **Persistência:** Append-only — **nada é excluído**; arquivar é o estado terminal. Marcos via timestamps na própria tarefa.
- **Escala/implantação:** Médio porte, app stateless em container, escalável horizontalmente atrás de proxy.

---

## 2. Assumptions

1. **Auth própria** por e-mail + senha (hash **argon2id**), **sessão via cookie HTTP-only seguro**.
2. **Sessões persistidas no PostgreSQL** (store compartilhado entre instâncias) — sem Redis.
3. **Sem WebSockets/real-time**; interatividade só via HTMX (request → fragmento HTML).
4. **Sem qualquer endpoint de exclusão** (nem soft-delete) — arquivar é o fim da linha.
5. **Prioridade** = enum `low | medium | high`, default `medium`.
6. **PostgreSQL único** (sem réplicas de leitura).
7. **Costura para OIDC futuro:** a arquitetura de auth prevê integração futura com provedor OIDC/OAuth, mas **não** a implementa agora (YAGNI). Ver §9.

---

## 3. Decision Log

| # | Decisão | Alternativas consideradas | Por quê |
|---|---------|---------------------------|---------|
| D1 | Go full-stack (HTMX + templ), server-rendered | SPA React/Vue/Svelte | Linguagem única, simplicidade, sem build JS separado |
| D2 | PostgreSQL único | — | Padrão Brisanet; suficiente p/ escala média |
| D3 | Estados: `pending → in_progress → done → archived` | +`cancelled` / ciclo simples | Riqueza suficiente sem inflar a máquina |
| D4 | Append-only, sem exclusão; arquivar é terminal | soft-delete / hard-delete | Máxima auditabilidade, foco nas transições |
| D5 | Marcos via timestamps na tarefa | tabela de log de transições | Capta os marcos sem custo de auditoria completa |
| D6 | Auth própria (e-mail+senha) + sessão em cookie | JWT / SSO já | Casa com server-rendered; OIDC fica via costura |
| D7 | Sessões persistidas no PostgreSQL | Redis / in-memory | Stateless multi-instância sem nova dependência |
| D8 | Arquitetura em **vertical slices** por feature | camadas / hexagonal | Alta coesão por feature; navegação por contexto de negócio |
| D9 | `done` só transita para `archived` (sem reabrir) | reabrir done→in_progress/pending | Concluído é compromisso final; reforça o terminal |
| D10 | `users.updated_at` rastreado via trigger `BEFORE UPDATE` | só `created_at` / no service | Auditoria de mudanças; nenhuma escrita escapa |
| D11 | Concorrência via `SELECT ... FOR UPDATE` (pessimista) | UPDATE otimista por estado esperado | Clareza de raciocínio; serializa transições da mesma tarefa |
| D12 | `ErrNotOwner` responde **404** (não 403) | 403 explícito | Não vaza existência de tarefas alheias |

---

## 4. Estrutura de pastas e arquitetura macro

```
todo/
├── cmd/server/main.go         # bootstrap: config, db pool, router, graceful shutdown
├── internal/
│   ├── platform/              # cross-cutting (sem regra de negócio)
│   │   ├── database/          # pool pgx, migrations runner
│   │   ├── session/           # store de sessão em Postgres + middleware
│   │   ├── web/               # helpers de render templ, csrf, error handling
│   │   └── config/            # env vars
│   ├── auth/                  # SLICE: login, logout, signup
│   │   ├── handler.go         # rotas HTTP + render de views
│   │   ├── service.go         # regras (hash senha, criar sessão)
│   │   ├── store.go           # acesso a users (pgx)
│   │   ├── views.templ        # telas de login/signup
│   │   └── identity.go        # COSTURA p/ OIDC futuro (interface Authenticator)
│   └── tasks/                 # SLICE: o núcleo
│       ├── handler.go         # rotas + fragmentos HTMX
│       ├── service.go         # casos de uso + transações
│       ├── store.go           # acesso a tasks (pgx)
│       ├── state.go           # ★ máquina de estados PURA (sem I/O)
│       ├── task.go            # entidade Task, Status, Priority
│       └── views.templ        # lista, item, formulários, fragmentos
├── migrations/                # *.sql versionadas
└── docs/DESIGN.md
```

**Princípios:**
- Cada slice é autossuficiente (handler → service → store), alta coesão.
- `platform` não conhece os slices; os slices dependem de `platform`, nunca o contrário.
- `tasks/state.go` é o coração: função pura `CanTransition(from, to) error` + tabela de transições. Zero dependência de DB → 100% testável em unidade.
- `auth/identity.go` define uma interface `Authenticator` cuja única implementação hoje é senha; amanhã um `OIDCAuthenticator` entra sem tocar nos handlers.

---

## 5. Máquina de estados (núcleo de domínio)

**Estados (`Status`):** `pending`, `in_progress`, `done`, `archived`.

**Diagrama:**
```
pending ⇄ in_progress → done → archived
   │           │          │       ▲
   └───────────┴──────────┴───────┘  (arquivar a partir de qualquer não-arquivado)

archived = TERMINAL (irreversível)
```

**Tabela de transições permitidas:**
| De \ Para | pending | in_progress | done | archived |
|-----------|:-------:|:-----------:|:----:|:--------:|
| **pending**     | — | ✅ iniciar | — | ✅ arquivar |
| **in_progress** | ✅ pausar | — | ✅ concluir | ✅ arquivar |
| **done**        | — | — | — | ✅ arquivar |
| **archived**    | — | — | — | — (terminal) |

**Efeitos sobre timestamps de marco (aplicados na transição):**
- → `in_progress`: seta `started_at` **se ainda nulo** (preserva o primeiro início).
- → `done`: seta `completed_at = now()`.
- → `pending` (pausar): **não** limpa marcos anteriores (a história é preservada).
- → `archived`: seta `archived_at = now()`.

**Contrato puro:**
```go
func CanTransition(from, to Status) error          // nil se permitida; erro tipado se não
func (t *Task) Apply(to Status, now time.Time) error // valida + ajusta marcos
```

A validação acontece **no domínio**, antes de qualquer escrita. O `service` apenas orquestra: carregar → `Apply` → persistir em transação.

---

## 6. Modelo de dados (PostgreSQL)

```sql
-- users
CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,          -- argon2id
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- sessions (store compartilhado entre instâncias)
CREATE TABLE sessions (
    token       TEXT PRIMARY KEY,          -- aleatório, opaco
    user_id     BIGINT NOT NULL REFERENCES users(id),
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);  -- limpeza

-- enums nativos (integridade no banco)
CREATE TYPE task_status   AS ENUM ('pending','in_progress','done','archived');
CREATE TYPE task_priority AS ENUM ('low','medium','high');

-- tasks
CREATE TABLE tasks (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       BIGINT NOT NULL REFERENCES users(id),
    title         TEXT NOT NULL CHECK (length(trim(title)) > 0),
    description   TEXT NOT NULL DEFAULT '',
    status        task_status NOT NULL DEFAULT 'pending',
    priority      task_priority NOT NULL DEFAULT 'medium',
    due_date      DATE,                     -- opcional
    started_at    TIMESTAMPTZ,              -- marco
    completed_at  TIMESTAMPTZ,              -- marco
    archived_at   TIMESTAMPTZ,              -- marco
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- consultas eficientes: "minhas pendentes" e "minhas arquivadas"
CREATE INDEX idx_tasks_user_status ON tasks(user_id, status);
CREATE INDEX idx_tasks_user_due ON tasks(user_id, due_date)
    WHERE status <> 'archived';            -- índice parcial: lista ativa enxuta
```

**Decisões de modelagem:**
- `ENUM` nativo reforça a integridade dos estados na camada de dados (defesa em profundidade com a máquina de estados em Go).
- Índice `(user_id, status)` torna eficiente filtrar lista ativa vs. arquivadas.
- Índice **parcial** excluindo `archived` mantém a lista ativa enxuta mesmo com muitas arquivadas acumuladas (append-only ⇒ arquivadas só crescem).
- `updated_at` mantido por **trigger `BEFORE UPDATE`** em `users` e `tasks` (D10) — nenhuma escrita escapa.

> Nota Brisanet: antes da implementação, validar nomenclatura, ownership (`brisamaster`) e padrões da casa com o **dba-partner**.

---

## 7. Fluxo HTTP + HTMX

**Rotas (`tasks` slice):**
| Método | Rota | Ação | Resposta HTMX |
|--------|------|------|---------------|
| GET | `/tasks` | Página completa: lista ativa + filtro | HTML completo |
| GET | `/tasks?view=archived` | Lista de arquivadas | HTML completo |
| POST | `/tasks` | Criar tarefa | Fragmento: novo `<li>` + reset do form |
| POST | `/tasks/{id}/transition` | Mudar estado (`to=in_progress\|pending\|done\|archived`) | Fragmento: `<li>` atualizado / removido |
| PATCH | `/tasks/{id}` | Editar título/descrição/prioridade/due | Fragmento: `<li>` atualizado |

**Rota única de transição:** `POST /tasks/{id}/transition?to=...`. O handler chama `service.Transition(taskID, userID, to)`, que carrega, valida via `CanTransition`, aplica e persiste. A regra mora num único lugar; transição inválida → 422.

**Padrão HTMX:**
- Cada `<li>` faz `hx-post` para `/transition`, com `hx-target` no próprio item e `hx-swap="outerHTML"`.
- Arquivar na visão ativa → item removido do DOM.
- Criar → item inserido no topo do `<ul>` (`hx-swap="afterbegin"`).

**Segurança transversal (`platform`):**
- Middleware de **sessão** resolve `user_id` do cookie; rotas de `tasks` exigem sessão.
- **Ownership:** todo acesso filtra por `user_id` no `WHERE` (não só em memória).
- **CSRF:** token por sessão validado em todo `POST`/`PATCH` (header HTMX).

---

## 8. Tratamento de erros e casos de borda

**Filosofia:** erros tipados no domínio, traduzidos para HTTP na borda. Sem `panic` em fluxo normal.

```go
var ErrInvalidTransition = errors.New("transição de estado inválida")
var ErrTaskNotFound      = errors.New("tarefa não encontrada")
var ErrNotOwner          = errors.New("acesso negado")
```

**Mapa erro → HTTP → UX:**
| Erro | Status | Resposta HTMX |
|------|:------:|---------------|
| `ErrInvalidTransition` | 422 | Fragmento inline no item: "Não é possível ir de X para Y" |
| `ErrTaskNotFound` / `ErrNotOwner` | 404 | Tratados igual (não revela existência alheia) |
| Validação (título vazio) | 422 | Form re-renderizado com mensagem no campo |
| Sessão ausente/expirada | `HX-Redirect: /login` (ou 302) | Redireciona página inteira |
| Erro de infra (DB) | 500 | Fragmento genérico; detalhe no log |

**Casos de borda tratados:**
1. **Transição concorrente:** transação com `SELECT ... FOR UPDATE` na linha (D11). O segundo request relê o estado já mudado → `CanTransition` decide. Arquivar duas vezes → segundo vê `archived` → 422 amigável, marcos íntegros.
2. **Arquivar item já fora da visão:** idempotência defensiva — se já está no estado-alvo, responde sem 500.
3. **Título só com espaços:** `CHECK` no banco + trim no service.
4. **Due date no passado:** permitido (atrasada é válida); a UI só destaca. Não é erro.
5. **`ErrNotOwner` ⇒ 404** (D12), nunca 403.
6. **Sessão expirada em `hx-post`:** `HX-Redirect: /login` (navega página inteira, não injeta login em fragmento).
7. **Limpeza de sessões expiradas:** job no boot + ticker periódico deletando `sessions` vencidas (sem cron externo).

---

## 9. Costura para OIDC (evolução futura)

`auth/identity.go` define:
```go
type Authenticator interface {
    Authenticate(ctx context.Context, credentials Credentials) (UserID, error)
}
```
- **Hoje:** `PasswordAuthenticator` (e-mail + senha argon2id).
- **Amanhã:** `OIDCAuthenticator` implementa a mesma interface; handlers e gestão de sessão **não mudam**. A sessão (cookie + tabela `sessions`) permanece o mecanismo de estado pós-login, independente do método de autenticação.

Não implementado agora (YAGNI) — apenas a interface e o ponto de extensão.

---

## 10. Estratégia de testes

**1. Unidade — máquina de estados (`tasks/state.go`)** — prioridade máxima.
- Tabela-verdade completa: toda combinação `(from, to)` × esperado (16 células).
- Efeitos sobre marcos (set único de `started_at`, pausar não apaga marcos, etc.).
- Pura, sem DB.

**2. Integração — slices contra Postgres real** (`testcontainers-go` ou DB de teste).
- `store`/`service`: criar, listar pendentes vs. arquivadas (valida índices/filtros), transição em transação.
- **Concorrência:** duas goroutines arquivando a mesma tarefa → exatamente uma vence; marcos íntegros (valida `FOR UPDATE`).
- **Ownership:** usuário B não enxerga/altera tarefa de A.
- `auth/service`: hash/verify de senha, criação e expiração de sessão.

**3. Handler/HTTP — poucos, focados.**
- `httptest`: transição inválida → 422; sessão ausente → `HX-Redirect`; CSRF ausente → rejeitado.
- Smoke de render templ (fragmento `<li>` esperado).

**Fora de escopo (YAGNI):** E2E de browser, testes de carga — evolução futura.

**Convenção:** cada slice carrega seus `_test.go`; `state_test.go` é o documento vivo das regras de transição.

---

## 11. Requisitos não-funcionais

| Dimensão | Decisão |
|----------|---------|
| **Performance** | Índices `(user_id, status)` e parcial p/ lista ativa; render server-side leve. |
| **Escala** | App stateless em container, escalável horizontal atrás de proxy; sessões compartilhadas no Postgres. |
| **Segurança** | Senha argon2id; cookie HTTP-only/Secure/SameSite; CSRF por sessão; ownership no `WHERE`; 404 em vez de 403. |
| **Confiabilidade** | Transições em transação com lock pessimista; graceful shutdown; PostgreSQL único. |
| **Manutenção** | Vertical slices coesos; domínio puro testável; máquina de estados centralizada. |

---

## 12. Próximos passos

- [ ] Validação do modelo de dados com **dba-partner** (nomenclatura, ownership, padrões Brisanet).
- [ ] Plano de implementação incremental (scaffolding → migrations → domínio/state → store → service → handlers/views → auth → testes).
