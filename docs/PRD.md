# PRD — To-Do App (Referência Arquitetural)

> Versão: 1.0
> Data: 2026-05-29
> Status: **Aprovado para implementação**
> Baseado em: `docs/DESIGN.md` (design validado)

---

## 1. Executive Summary

### Problema

Não existe uma referência arquitetural interna que demonstre, de forma concreta, como construir um serviço Go full-stack com: máquina de estados explícita, persistência append-only, autenticação própria stateless-safe e interatividade server-rendered — sem os trade-offs de um SPA separado.

### Solução Proposta

Um To-Do App de múltiplos usuários, construído em **Go + HTMX + templ + PostgreSQL**, cuja qualidade de design supera sua utilidade como gerenciador de tarefas. O núcleo é a máquina de estados `pending → in_progress → done → archived`, com transições explicitamente validadas no domínio, persistência append-only e sessões compartilhadas no banco.

### Critérios de Sucesso (KPIs)

| # | Critério | Meta mensurável |
|---|----------|-----------------|
| K1 | Cobertura da máquina de estados | 100% das 16 células da tabela de transições cobertas por testes unitários |
| K2 | Integridade de concorrência | Zero corrida de dados em teste de 2 goroutines arquivando a mesma tarefa (`FOR UPDATE`) |
| K3 | Isolamento de propriedade | Usuário B não lê nem altera tarefa de A — validado por teste de integração |
| K4 | Ausência de vazamento de existência | `ErrNotOwner` retorna 404 (não 403) em 100% dos cenários |
| K5 | Ausência de endpoint de exclusão | `DELETE /tasks/*` inexistente; nenhum registro removido do banco em produção |

---

## 2. User Experience & Functionality

### 2.1 Personas

**Persona A — Usuário autenticado**
- Qualquer pessoa com conta criada no sistema.
- Gerencia suas próprias tarefas; não enxerga as de outros.
- Acessa via navegador web; não usa aplicativo móvel.

**Persona B — Desenvolvedor/Mantenedor** _(consumidor interno do design)_
- Lê o código como referência arquitetural.
- Espera encontrar domínio puro testável, slices coesos e decisões rastreáveis no DESIGN.md.

---

### 2.2 User Stories & Acceptance Criteria

#### US-01 — Criar conta

> _Como visitante, quero criar uma conta com e-mail e senha para acessar minhas tarefas._

**Critérios de Aceite:**
- [ ] Formulário aceita `email` (RFC 5321) e `password` (mínimo 8 caracteres).
- [ ] Senha armazenada exclusivamente como hash **argon2id** — nenhum plain-text persiste.
- [ ] E-mail único: tentativa de registro com e-mail já cadastrado retorna 422 com mensagem no campo, sem revelar se o e-mail "existe".
- [ ] Após cadastro bem-sucedido, sessão criada automaticamente e cookie `HTTP-only; Secure; SameSite=Lax` emitido.
- [ ] Campos em branco retornam 422 com erro inline no campo correspondente (fragmento HTMX).

#### US-02 — Autenticar

> _Como usuário cadastrado, quero fazer login com e-mail e senha para acessar minhas tarefas._

**Critérios de Aceite:**
- [ ] Credenciais corretas → sessão criada, token opaco persistido em `sessions`, cookie emitido.
- [ ] Credenciais incorretas → 401 com mensagem genérica ("credenciais inválidas") — sem distinguir e-mail vs. senha inexistentes.
- [ ] Sessão expira após período configurável; após expiração, qualquer requisição autenticada retorna `HX-Redirect: /login` (redireciona a página inteira, não injeta login em fragmento HTMX).
- [ ] Sessões persistidas no PostgreSQL; múltiplas instâncias da aplicação compartilham o mesmo store.

#### US-03 — Encerrar sessão

> _Como usuário autenticado, quero fazer logout para invalidar minha sessão._

**Critérios de Aceite:**
- [ ] `POST /logout` invalida o token de sessão no banco (linha deletada de `sessions`).
- [ ] Cookie removido (`Max-Age=0`) na resposta.
- [ ] Reuso do token após logout retorna `HX-Redirect: /login`.

#### US-04 — Criar tarefa

> _Como usuário autenticado, quero criar uma tarefa com título, descrição opcional, prioridade e data de vencimento opcional._

**Critérios de Aceite:**
- [ ] Campos: `title` (obrigatório), `description` (opcional, default vazio), `priority` (`low|medium|high`, default `medium`), `due_date` (opcional, tipo `DATE`).
- [ ] `title` com apenas espaços é rejeitado com 422 e mensagem no campo — validado no service (trim) **e** enforced pelo `CHECK` no banco.
- [ ] Tarefa criada com `status = 'pending'`.
- [ ] Resposta HTMX: novo `<li>` inserido no topo do `<ul>` da lista ativa (`hx-swap="afterbegin"`); formulário resetado.
- [ ] `due_date` no passado é **aceito** sem erro — data atrasada é válida; a UI só a destaca visualmente.

#### US-05 — Listar tarefas ativas

> _Como usuário autenticado, quero ver a lista das minhas tarefas ativas (não arquivadas), com seus estados e prioridades._

**Critérios de Aceite:**
- [ ] `GET /tasks` retorna HTML completo com tarefas do usuário logado onde `status <> 'archived'`.
- [ ] Tarefas de outros usuários **não aparecem** — filtro por `user_id` no `WHERE` (não apenas em memória).
- [ ] Cada item exibe: título, prioridade, status, `due_date` (se preenchida), botões de transição disponíveis para o estado atual.
- [ ] `due_date` passada é destacada visualmente (ex.: texto vermelho).

#### US-06 — Listar tarefas arquivadas

> _Como usuário autenticado, quero ver minhas tarefas arquivadas, separadas das ativas._

**Critérios de Aceite:**
- [ ] `GET /tasks?view=archived` retorna apenas tarefas com `status = 'archived'` do usuário.
- [ ] Tarefas arquivadas não exibem botões de transição (estado terminal).
- [ ] Exibe os marcos de tempo (`started_at`, `completed_at`, `archived_at`) quando preenchidos.

#### US-07 — Executar transições de estado

> _Como usuário autenticado, quero avançar ou recuar o estado de uma tarefa conforme permitido pela máquina de estados._

**Critérios de Aceite:**
- [ ] Transições permitidas (conforme tabela do DESIGN.md §5):
  - `pending → in_progress` (iniciar)
  - `in_progress → pending` (pausar)
  - `in_progress → done` (concluir)
  - `pending → archived`, `in_progress → archived`, `done → archived` (arquivar)
- [ ] Transições **não permitidas** retornam **422** com fragmento inline no item: _"Não é possível ir de X para Y"_.
- [ ] `archived → qualquer` retorna 422 (estado terminal, irreversível).
- [ ] Rota única: `POST /tasks/{id}/transition?to={status}`.
- [ ] Efeitos sobre marcos:
  - → `in_progress`: `started_at` setado **somente se ainda nulo** (preserva o primeiro início).
  - → `done`: `completed_at = now()`.
  - → `archived`: `archived_at = now()`.
  - → `pending` (pausar): marcos anteriores **não são limpos**.
- [ ] Concorrência: duas requisições simultâneas de arquivamento para a mesma tarefa → exatamente uma sucede; a segunda recebe 422 amigável com marcos íntegros (garantido por `SELECT ... FOR UPDATE`).
- [ ] Resposta HTMX: fragmento atualiza o `<li>` via `hx-swap="outerHTML"`; arquivar na visão ativa remove o item do DOM.

#### US-08 — Editar tarefa

> _Como usuário autenticado, quero editar o título, descrição, prioridade ou data de vencimento de uma tarefa não arquivada._

**Critérios de Aceite:**
- [ ] `PATCH /tasks/{id}` aceita campos: `title`, `description`, `priority`, `due_date`.
- [ ] Campos não enviados não são alterados (patch parcial).
- [ ] `title` vazio ou só espaços retorna 422.
- [ ] Tarefas com `status = 'archived'` não podem ser editadas — retorna 422.
- [ ] Resposta HTMX: fragmento `<li>` atualizado com `hx-swap="outerHTML"`.

#### US-09 — Segurança e ownership

> _Como usuário autenticado, quero ter garantia de que não consigo acessar nem modificar tarefas de outros usuários._

**Critérios de Aceite:**
- [ ] Toda query de leitura/escrita em `tasks` inclui `WHERE user_id = $userID` no banco (não só verificação em memória).
- [ ] Acesso a tarefa inexistente **ou** de outro usuário → **404** (nunca 403 — não revela existência).
- [ ] CSRF: todo `POST`/`PATCH` valida token por sessão; requisição sem token válido retorna 403.
- [ ] Cookie: `HTTP-only; Secure; SameSite=Lax`.

---

### 2.3 Escopo Negativo — O Que NÃO Será Construído

Esta seção é tão importante quanto o escopo positivo. Qualquer pedido fora desta lista requer nova decisão explícita no DESIGN.md.

#### Funcionalidades de usuário

| # | Fora de escopo | Justificativa |
|---|----------------|---------------|
| N-01 | **Exclusão de tarefas** (soft ou hard delete) | Decisão D4: append-only, arquivar é o fim da linha |
| N-02 | **Reabertura de tarefas concluídas** (`done → in_progress/pending`) | Decisão D9: `done` é compromisso final |
| N-03 | **Compartilhamento de tarefas entre usuários** | Isolamento por dono é um pilar do design |
| N-04 | **Subtarefas / listas aninhadas** | Fora do escopo de referência arquitetural |
| N-05 | **Tags, categorias ou projetos** | Complexidade não justificada pelo objetivo |
| N-06 | **Notificações (e-mail, push, webhook)** | Sem infra de filas/workers definida |
| N-07 | **Busca full-text** | Fora do MVP; índice não modelado |
| N-08 | **Ordenação ou reordenação manual** | Complexidade não justificada |
| N-09 | **Upload de anexos** | Sem storage externo definido |
| N-10 | **API REST/JSON pública** | App é server-rendered; sem cliente externo definido |

#### Autenticação e usuários

| # | Fora de escopo | Justificativa |
|---|----------------|---------------|
| N-11 | **Login via OIDC/OAuth** (Google, GitHub, etc.) | Decisão D6: auth própria hoje; costura OIDC prevista mas não implementada (YAGNI) |
| N-12 | **Recuperação de senha por e-mail** | Sem infra de SMTP definida |
| N-13 | **Verificação de e-mail no cadastro** | Sem infra de SMTP definida |
| N-14 | **Múltiplas sessões simultâneas por usuário (gerenciamento)** | Cookie único; não há tela de "dispositivos ativos" |
| N-15 | **Roles / permissões administrativas** | Sem requisito de admin |

#### Infra e operação

| # | Fora de escopo | Justificativa |
|---|----------------|---------------|
| N-16 | **Redis ou qualquer cache externo** | Decisão D7: sessões no PostgreSQL |
| N-17 | **WebSockets / Server-Sent Events** | Decisão D3: sem real-time |
| N-18 | **Réplica de leitura do PostgreSQL** | Decisão D6: PostgreSQL único |
| N-19 | **Testes E2E de browser** (Playwright, Cypress) | Evolução futura (DESIGN.md §10) |
| N-20 | **Testes de carga / benchmark** | Evolução futura |
| N-21 | **Dashboard de métricas / observabilidade** | Sem Prometheus/Grafana definidos |
| N-22 | **CI/CD pipeline** | Fora do escopo desta referência |

---

## 3. Especificações Técnicas

### 3.1 Stack

| Componente | Tecnologia |
|------------|------------|
| Linguagem | Go (versão TBD — última estável) |
| Templates | `templ` (compile-time safe) |
| Interatividade | HTMX (requests → fragmentos HTML) |
| Banco de dados | PostgreSQL (único, sem réplica) |
| Driver | `pgx/v5` |
| Migrations | SQL versionado em `migrations/` |
| Hash de senha | `argon2id` |
| Testes de integração | `testcontainers-go` ou banco de teste local |

### 3.2 Arquitetura de Componentes

```
cmd/server/main.go
  └── bootstrap: config → pool pgx → router → graceful shutdown

internal/platform/          (cross-cutting, zero regra de negócio)
  ├── database/              pool pgx + migrations runner
  ├── session/               store Postgres + middleware de auth
  ├── web/                   render templ, CSRF, error handling
  └── config/                env vars

internal/auth/              (SLICE)
  ├── handler.go             rotas HTTP + render de views
  ├── service.go             hash senha, criar/invalidar sessão
  ├── store.go               acesso à tabela users (pgx)
  ├── views.templ            telas login/signup
  └── identity.go            interface Authenticator (costura OIDC)

internal/tasks/             (SLICE — núcleo de domínio)
  ├── handler.go             rotas + fragmentos HTMX
  ├── service.go             casos de uso + transações
  ├── store.go               acesso à tabela tasks (pgx)
  ├── state.go               ★ máquina de estados PURA (zero I/O)
  ├── task.go                entidade Task, Status, Priority
  └── views.templ            lista, item, formulários, fragmentos
```

**Regra de dependência:** `platform` não conhece os slices; slices dependem de `platform`, nunca o contrário.

### 3.3 Rotas HTTP

| Método | Rota | Ação | Auth obrigatória |
|--------|------|------|:----------------:|
| GET | `/` | Redireciona para `/tasks` ou `/login` | — |
| GET | `/signup` | Formulário de cadastro | Não |
| POST | `/signup` | Criar conta | Não |
| GET | `/login` | Formulário de login | Não |
| POST | `/login` | Autenticar | Não |
| POST | `/logout` | Encerrar sessão | Sim |
| GET | `/tasks` | Lista ativa | Sim |
| GET | `/tasks?view=archived` | Lista arquivada | Sim |
| POST | `/tasks` | Criar tarefa | Sim |
| PATCH | `/tasks/{id}` | Editar tarefa | Sim |
| POST | `/tasks/{id}/transition` | Transição de estado | Sim |

### 3.4 Modelo de Dados

Ver `docs/DESIGN.md §6` para DDL completo. Resumo de decisões críticas:

- `task_status` e `task_priority` como **ENUM nativo** PostgreSQL (integridade na camada de dados).
- Índice `(user_id, status)` para queries de lista ativa.
- Índice **parcial** `(user_id, due_date) WHERE status <> 'archived'` para lista ativa com due_date.
- `updated_at` mantido por **trigger `BEFORE UPDATE`** em `users` e `tasks`.
- Nenhuma coluna de soft-delete; **nenhuma linha é removida de `tasks`**.

> **Pré-requisito:** modelo de dados deve ser validado pelo **dba-partner** (nomenclatura, ownership `brisamaster`, padrões Brisanet) antes da primeira migration em ambiente compartilhado.

### 3.5 Segurança

| Controle | Implementação |
|----------|---------------|
| Hash de senha | argon2id (resistente a GPU/ASIC) |
| Sessão | Token opaco aleatório, persistido no Postgres |
| Cookie | `HTTP-only; Secure; SameSite=Lax` |
| CSRF | Token por sessão, validado em todo POST/PATCH via header HTMX |
| Ownership | `WHERE user_id = $userID` em toda query de tasks (banco, não memória) |
| Vazamento de existência | `ErrNotOwner` → 404, nunca 403 |
| Concorrência | `SELECT ... FOR UPDATE` na linha de task (lock pessimista) |

### 3.6 Tratamento de Erros — Contrato

| Erro de domínio | HTTP | Resposta HTMX |
|-----------------|:----:|---------------|
| `ErrInvalidTransition` | 422 | Fragmento inline no item |
| `ErrTaskNotFound` | 404 | Página de erro |
| `ErrNotOwner` | 404 | Página de erro (igual ao anterior) |
| Validação (título vazio, etc.) | 422 | Form re-renderizado com mensagem no campo |
| Sessão ausente/expirada | 302 / `HX-Redirect` | Redireciona para `/login` (página inteira) |
| Erro de infra (DB) | 500 | Fragmento genérico; detalhe no log |
| CSRF inválido | 403 | — |

**Sem `panic` em fluxo normal.** Erros tipados no domínio, traduzidos para HTTP exclusivamente nos handlers.

---

## 4. Estratégia de Testes

### Pirâmide

```
         [Handler/HTTP]       — poucos, focados em contratos HTTP
        [Integração (DB)]     — slices contra Postgres real
      [Unidade — state.go]    — prioridade máxima, zero I/O
```

### 4.1 Testes Unitários — `tasks/state.go`

**Cobertura obrigatória (K1):** tabela-verdade completa das 16 células `(from, to)`.

| Caso | Esperado |
|------|----------|
| Todas as 6 transições permitidas | `nil` |
| As 10 transições proibidas | `ErrInvalidTransition` |
| `archived → qualquer` | `ErrInvalidTransition` |
| `→ in_progress`: `started_at` nulo → setado | `started_at != nil` |
| `→ in_progress`: `started_at` já preenchido → preservado | valor original intacto |
| `→ done`: `completed_at` setado | `completed_at != nil` |
| `→ pending` (pausar): marcos anteriores intactos | sem alteração em `started_at` |
| `→ archived`: `archived_at` setado | `archived_at != nil` |

### 4.2 Testes de Integração — Slices contra Postgres Real

**Tasks:**
- Criar tarefa → aparece em lista ativa; não aparece em lista arquivada.
- Filtro por `user_id`: usuário B não enxerga tarefa de A (**K3**).
- Transição válida → estado e marcos persistidos.
- Transição inválida → estado não alterado, `ErrInvalidTransition` retornado.
- **Concorrência (K2):** 2 goroutines arquivando a mesma tarefa → exatamente 1 sucede; marcos íntegros.
- Índice parcial: lista ativa não retorna arquivadas (consulta eficiente verificada).

**Auth:**
- Hash e verify de senha argon2id.
- Criação de sessão → token persiste no banco.
- Sessão expirada → autenticação rejeitada.
- Logout → token removido do banco.

### 4.3 Testes de Handler/HTTP

- Transição inválida → 422.
- Sessão ausente → `HX-Redirect: /login`.
- CSRF ausente → 403.
- `ErrNotOwner` → 404 (não 403) (**K4**).
- Smoke de render: fragmento `<li>` contém elementos esperados.

---

## 5. Riscos & Roadmap

### 5.1 Riscos Técnicos

| Risco | Probabilidade | Impacto | Mitigação |
|-------|:---:|:---:|-----------|
| Lock pessimista (`FOR UPDATE`) cria contenção em listas grandes | Baixa | Médio | Escopo do lock é a linha da tarefa, não a tabela; aceitável para escala média |
| Acúmulo de sessões expiradas degrada `sessions` | Média | Baixo | Job de limpeza no boot + ticker periódico (sem cron externo) |
| `argon2id` lento em hardware fraco | Baixa | Baixo | Parâmetros configuráveis; tempo de login aceitável |
| Migrations incompatíveis com ENUM nativo ao adicionar estados | Média | Alto | Qualquer adição de estado requer `ALTER TYPE ... ADD VALUE` — documentar como breaking change |

### 5.2 Roadmap

#### MVP (esta entrega)

- [ ] Scaffolding: estrutura de pastas, `cmd/server`, `platform/`
- [ ] Migrations: `users`, `sessions`, `tasks` (ENUMs + índices + triggers)
- [ ] Domínio: `tasks/task.go`, `tasks/state.go` + `state_test.go` (tabela-verdade completa)
- [ ] Store + Service: `tasks` e `auth` contra Postgres real
- [ ] Handlers + Views templ: todas as rotas da tabela §3.3
- [ ] Middleware: sessão, CSRF, ownership
- [ ] Testes de integração e handler
- [ ] Validação do modelo com **dba-partner**

#### v1.1 (evolução futura)

- [ ] Busca por título (índice `pg_trgm` ou full-text)
- [ ] Paginação da lista ativa e arquivada
- [ ] Testes E2E de browser (Playwright)

#### v2.0 (evolução futura)

- [ ] `OIDCAuthenticator` (costura já prevista em `auth/identity.go`)
- [ ] Recuperação de senha por e-mail (requer SMTP)
- [ ] Observabilidade (métricas, tracing)

---

## Apêndice A — Decisões de Design Referenciadas

Todas as decisões arquiteturais (D1–D12) estão documentadas com justificativas em `docs/DESIGN.md §3`. Este PRD não as replica — apenas as referencia. Conflitos entre PRD e DESIGN.md devem ser resolvidos atualizando o DESIGN.md com nova decisão numerada.
