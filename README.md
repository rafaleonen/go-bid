# go-bid

> 📚 **Projeto de estudo.** O objetivo do go-bid é aprender conceitos de **Go** aplicados a **HTTP** e **WebSocket**, usando [chi](https://github.com/go-chi/chi) como router e [gorilla/websocket](https://github.com/gorilla/websocket) para as conexões em tempo real. Ele não foi pensado para uso em produção.

O go-bid é uma API de leilões: usuários se cadastram, fazem login, cadastram produtos e cada produto abre um leilão em que os participantes acompanham os lances em tempo real via WebSocket.

## Conceitos praticados

- **HTTP com chi**: rotas agrupadas e versionadas (`/api/v1`), middlewares globais e por grupo, parâmetros de rota.
- **WebSocket com gorilla/websocket**: upgrade de uma requisição HTTP para WebSocket e salas de leilão com broadcast de mensagens.
- **Goroutines e channels**: cada sala de leilão roda em uma goroutine própria e recebe eventos (`Register`, `Unregister`, `Broadcast`) por channels, com `select`.
- **Context**: o fim do leilão é controlado por um `context.WithDeadline` baseado no `auction_end` do produto.
- **Sessões**: autenticação por cookie com [scs](https://github.com/alexedwards/scs), com as sessões salvas no Postgres.
- **Postgres**: acesso com [pgx](https://github.com/jackc/pgx), queries tipadas geradas pelo [sqlc](https://sqlc.dev) e migrations com [tern](https://github.com/jackc/tern).
- **Validação e JSON**: decode e validação genéricos (`jsonutils.DecodeValidJson[T]`) com rejeição de campos desconhecidos.

## Como funciona

O **PostgreSQL** guarda os dados persistentes:

- **Usuários**: cadastro com senha em hash (bcrypt) e login.
- **Sessões**: o token do cookie e os dados da sessão.
- **Produtos**: cada produto tem preço base e data de fim do leilão (`auction_end`).
- **Lances** (`bids`).

Os **leilões (auctions) ficam em memória.** Ao criar um produto, a API cria uma `AuctionRoom` e a registra no `AuctionLobby`, um `map` protegido por mutex. Os clientes conectados por WebSocket também ficam em memória, dentro da sala.

> ⚠️ Como as salas ficam só em memória, **reiniciar a API apaga todos os leilões abertos**. Isso inclui os restarts automáticos do Air ao salvar um arquivo. Produtos criados antes do restart continuam no banco, mas o subscribe retorna `"the auction has ended."`. Para testar, crie um produto novo depois que a API subir.

## Estrutura

```
cmd/
├── api/          # entrypoint da API HTTP + WebSocket
├── terndotenv/   # roda as migrations carregando o .env (equivalente a `task db:migrate`)
└── channel/      # aplicação à parte para estudar channels e goroutines
internal/
├── api/          # router (chi), handlers HTTP/WS e middleware de autenticação
├── service/      # regras de negócio (usuários, produtos, lances, salas de leilão)
├── usecase/      # structs de request e suas validações
├── validator/    # helpers de validação
├── jsonutils/    # encode/decode de JSON
└── store/pgstore/
    ├── migrations/  # migrations do tern
    ├── queries/     # SQL de origem para o sqlc
    └── *.go         # código gerado pelo sqlc (não editar)
```

## Pré-requisitos

- [Go](https://go.dev/dl/) (versão definida no `go.mod`)
- [Docker](https://docs.docker.com/get-docker/) com Docker Compose
- [Task](https://taskfile.dev): executa os comandos do `Taskfile.yml`
- [tern](https://github.com/jackc/tern): migrations
- [sqlc](https://sqlc.dev): geração de código a partir do SQL
- [Air](https://github.com/air-verse/air): hot reload em desenvolvimento

```bash
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/jackc/tern/v2@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/air-verse/air@latest
```

## Configuração

Crie um arquivo `.env` na raiz do projeto:

```env
ENVIROMENT=development

GOBID_POSTGRES_HOST=localhost
GOBID_POSTGRES_PORT=5432
GOBID_POSTGRES_DB=gobid
GOBID_POSTGRES_USER=postgres
GOBID_POSTGRES_PASSWORD=<sua-senha>

# chave de 32 bytes para o CSRF (o middleware de CSRF está desativado por enquanto)
GOBID_CSRF_KEY=<sua-chave>
```

O `.env` é usado pelo Docker Compose, pelo Taskfile (`dotenv`), pelo `tern.conf` e pela API (via `godotenv`).

## Rodando o projeto

```bash
# 1. sobe o Postgres
docker compose up -d

# 2. aplica as migrations
task db:migrate

# 3. inicia a API com hot reload (Air)
task dev
```

A API fica disponível em `http://localhost:8080`.

### Comandos do Task

| Comando | O que faz |
|---|---|
| `task dev` | Inicia a API com hot reload (Air), que recompila e reinicia a cada alteração em arquivos `.go`. |
| `task db:migrate` | Aplica as migrations pendentes com o tern. |
| `task db:rollback` | Desfaz a última migration. |
| `task db:new -- <nome>` | Cria um novo arquivo de migration. Ex.: `task db:new -- create_bids_table`. |
| `task db:codegen` | Gera o código Go a partir das queries com o sqlc. Rode sempre que alterar `queries/` ou `migrations/`. |

### Outros executáveis em `cmd/`

**`cmd/terndotenv`**: faz o mesmo que `task db:migrate`. É um programa em Go que carrega o `.env` com o `godotenv` e executa o `tern migrate`. É útil para rodar as migrations sem ter o Task instalado:

```bash
go run ./cmd/terndotenv
```

**`cmd/channel`**: não faz parte da API. É uma aplicação isolada para entender **channels e goroutines**. Cinco goroutines tentam enviar seus ids para um channel enquanto a `main` lê devagar, e dá para observar o bloqueio de quem envia. A constante `useBuffer` alterna o channel entre **unbuffered** (o envio bloqueia até alguém ler) e **buffered** (o envio só bloqueia quando o buffer de 10 posições enche).

```bash
go run ./cmd/channel
```

## Endpoints

Base: `http://localhost:8080/api/v1`

| Método | Rota | Auth | Descrição |
|---|---|---|---|
| `POST` | `/users/signup` | — | Cria um usuário |
| `POST` | `/users/login` | — | Faz login e define o cookie `session` |
| `POST` | `/users/logout` | ✅ | Encerra a sessão |
| `GET` | `/products?page=1&page_size=20` | — | Lista produtos com paginação (máx. 100 por página) |
| `POST` | `/products/` | ✅ | Cadastra um produto e abre a sala de leilão em memória |
| `GET` (WS) | `/products/ws/subscribe/{product_id}` | ✅ | Conecta via WebSocket à sala de leilão do produto |

As rotas marcadas com ✅ exigem o cookie `session` retornado pelo login.

### Exemplos

**Cadastro**

```bash
curl -X POST http://localhost:8080/api/v1/users/signup \
  -H 'Content-Type: application/json' \
  -d '{"user_name":"rafael","email":"rafael@example.com","password":"Senha12345!","bio":"Olá!"}'
```

**Login** (salva o cookie em `cookies.txt`)

```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -c cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{"email":"rafael@example.com","password":"Senha12345!"}'
```

**Criar produto.** O `auction_end` precisa ser pelo menos 2 horas no futuro. Atenção ao fuso: `Z` é UTC; para o horário de Brasília use o offset `-03:00`.

```bash
curl -X POST http://localhost:8080/api/v1/products/ \
  -b cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{"product_name":"Notebook","description":"Notebook usado em bom estado","base_price":1500,"auction_end":"2026-12-31T18:00:00-03:00"}'
```

**Conectar no leilão via WebSocket** (ex.: com [wscat](https://github.com/websockets/wscat))

```bash
wscat -c "ws://localhost:8080/api/v1/products/ws/subscribe/<product_id>" \
  -H "Cookie: session=<token-do-login>"
```

> 💡 Alguns clientes de API (Bruno, Postman, Insomnia) não enviam automaticamente o cookie da sessão na conexão WebSocket. Se receber `401`, adicione o header `Cookie: session=<token>` manualmente na requisição WS.

## Status

Projeto em andamento. A parte de WebSocket (loops de leitura/escrita dos clientes e envio de lances pela conexão) ainda está sendo desenvolvida.
