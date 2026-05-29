## ADDED Requirements

### Requirement: Configuração via variáveis de ambiente

A aplicação MUST carregar sua configuração exclusivamente de variáveis de ambiente, com valores padrão que permitam execução local sem configuração explícita.

#### Scenario: Inicialização com defaults

- **WHEN** a aplicação é iniciada sem nenhuma variável de ambiente definida
- **THEN** o servidor sobe na porta 8080
- **AND** usa `postgres://localhost:5432/todo` como DSN padrão

#### Scenario: Configuração via env

- **WHEN** `PORT=9090` e `DATABASE_URL=postgres://prod/todo` estão definidos
- **THEN** o servidor escuta na porta 9090
- **AND** conecta ao banco de produção

---

### Requirement: Inicialização fail-fast do pool de banco

A aplicação MUST falhar na inicialização se não conseguir conectar ao banco de dados, em vez de subir com erros silenciosos em runtime.

#### Scenario: Banco indisponível no boot

- **WHEN** o banco de dados não está acessível ao iniciar
- **THEN** a aplicação encerra imediatamente com log de erro descritivo
- **AND** retorna exit code não-zero

#### Scenario: Banco disponível

- **WHEN** o banco responde ao Ping inicial
- **THEN** a aplicação continua o bootstrap e registra "database connected" no log

---

### Requirement: Router HTTP com middleware em camadas

O servidor SHALL montar um router chi com middleware de recuperação, sessão e CSRF antes de registrar as rotas dos slices.

#### Scenario: Recuperação de panic

- **WHEN** um handler entra em panic durante uma requisição
- **THEN** o middleware Recoverer captura e retorna 500
- **AND** o servidor continua aceitando requisições

#### Scenario: Requisição POST sem token CSRF

- **WHEN** uma requisição POST chega sem o header `X-CSRF-Token` válido
- **THEN** o servidor responde 403

---

### Requirement: Graceful shutdown

O servidor MUST aguardar requisições em andamento antes de encerrar ao receber sinal de término.

#### Scenario: SIGTERM recebido

- **WHEN** o processo recebe `SIGTERM` ou `SIGINT`
- **THEN** o servidor para de aceitar novas conexões
- **AND** aguarda até 10 segundos para requisições em andamento concluírem
- **AND** fecha o pool de conexões do banco antes de encerrar

---

### Requirement: Redirect HTMX para sessão expirada

O servidor SHALL responder com `HX-Redirect` ao invés de um redirect HTTP padrão quando a sessão expirar em uma requisição HTMX, para que o cliente navegue a página inteira ao invés de injetar o login em um fragmento.

#### Scenario: Sessão expirada em request HTMX

- **WHEN** uma requisição HTMX chega com sessão ausente ou expirada
- **THEN** a resposta tem status 200 com header `HX-Redirect: /login`
- **AND** o navegador navega para `/login` como página inteira

#### Scenario: Sessão expirada em request normal

- **WHEN** uma requisição não-HTMX chega com sessão ausente ou expirada
- **THEN** a resposta é um redirect 302 para `/login`

## MODIFIED Requirements

### Requirement: Entry point de bootstrap

O `cmd/server/main.go` MUST orquestrar o bootstrap completo: carregar config, abrir pool de banco, montar router com middleware e iniciar servidor com graceful shutdown — não mais apenas comentários de placeholder.

#### Scenario: main.go compilável

- **WHEN** o desenvolvedor executa `go build ./cmd/server/`
- **THEN** o binário é gerado sem erros
- **AND** ao executar o binário, o servidor inicia e loga a porta em uso
