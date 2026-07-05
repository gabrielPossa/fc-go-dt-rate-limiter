# Rate Limiter em Go

Middleware de rate limiting para serviços web, com limitação por **IP** ou por **Token de acesso**, persistência em **Redis** e tempo de bloqueio configurável.

## Como funciona

Cada requisição passa pelo middleware, que extrai o IP do cliente e o token do header `API_KEY` e consulta o limiter:

1. Se o IP/Token está **bloqueado**, responde `429` imediatamente.
2. Senão, **incrementa** o contador da janela atual (default: 1 segundo).
3. Se o contador excede o limite, **bloqueia** o IP/Token pelo tempo configurado (`RL_BLOCK_DURATION`) e responde `429`.

Resposta quando o limite é excedido — status `429` com o corpo exato:

```text
you have reached the maximum number of requests or actions allowed within a certain time frame
```

**Precedência Token > IP**: se a requisição traz o header `API_KEY`, valem os limites de token (`RL_MAX_REQUESTS_TOKEN` ou o limite específico do token), ignorando o limite por IP.

## Execução

Requisitos: Docker e Docker Compose.

```bash
docker compose up --build
```

A aplicação sobe na porta **8080** com um Redis 8 ao lado. Teste:

```bash
# por IP
curl -i http://localhost:8080/

# por Token
curl -i -H "API_KEY: abc123" http://localhost:8080/
```

### Rodando os testes

```bash
docker compose run --rm test
```

(ou `go test ./...` com Go instalado — os testes não precisam de Redis externo: usam a estratégia em memória e um Redis embutido [miniredis]).

### Stress test

Ferramenta de carga incluída no repositório:

```bash
go run ./cmd/stress-test --url http://localhost:8080/ --requests 200 --concurrency 20

# exercitando a precedência Token > IP
go run ./cmd/stress-test --url http://localhost:8080/ --requests 200 --concurrency 20 --token abc123

# vários tokens simultâneos (gera 5 tokens aleatórios e distribui as requisições
# em round-robin; o relatório mostra cada token sendo limitado de forma independente)
go run ./cmd/stress-test --url http://localhost:8080/ --requests 500 --concurrency 20 --random-tokens 5
```

O relatório mostra a distribuição de status codes (200 × 429).

## Configuração

Todas as definições são feitas por variáveis de ambiente (ou arquivo `.env` na raiz — veja `.env.example`):

| Variável | Default | Descrição |
| --- | --- | --- |
| `PORT` | `8080` | Porta HTTP (apenas o número) |
| `REDIS_ADDRESS` | `redis:6379` | Endereço do Redis (`host:porta`) |
| `REDIS_PASS` | _(vazio)_ | Senha do Redis |
| `RL_MAX_REQUESTS` | `10` | Máx. de requisições por janela **por IP** |
| `RL_MAX_REQUESTS_TOKEN` | `100` | Máx. de requisições por janela **por Token** (default) |
| `RL_REQUEST_WINDOW` | `1s` | Tamanho da janela de contagem (`1s`, `500ms`, ...) |
| `RL_BLOCK_DURATION` | `30s` (código) / `5m` (compose) | Tempo de bloqueio após exceder o limite |
| `API_KEY_HEADER` | `API_KEY` | Nome do header que carrega o token |
| `TRUST_PROXY_HEADERS` | `false` | Honrar `X-Forwarded-For`/`X-Real-IP` (ligue **apenas** atrás de proxy confiável — os headers são forjáveis) |
| `DEBUG` | `false` | Logs de debug |

### Limite específico por token

Além do limite default (`RL_MAX_REQUESTS_TOKEN`), cada token pode ter um limite próprio, cadastrado direto no Redis — sem redeploy:

```bash
docker compose exec redis redis-cli SET rate_limiter:maxreqtoken:abc123 500
```

A partir daí, o token `abc123` passa a valer 500 req/janela.

## Arquitetura

```text
cmd/server            → composição: config (env), Redis, limiter, middlewares, webserver
internal/rateLimiter  → regra de negócio (Allow: precedência, contagem, bloqueio)
internal/Storages     → estratégias de persistência (Redis e memória)
internal/webserver    → wrapper fino do chi + graceful shutdown
pkg/Middlewares       → RateLimiter (HTTP ⇄ negócio) e Logging
pkg/utils             → env, logger, extração de IP
```

A separação segue duas fronteiras de interface:

- **Middleware ⇄ Limiter** — o middleware só conhece `Allow(ctx, ip, token) (bool, error)`; toda a lógica de precedência e bloqueio vive no limiter.
- **Limiter ⇄ Persistência (Strategy)** — o limiter só conhece a interface `RateLimiterStorage`:

```go
type RateLimiterStorage interface {
    Increment(ctx context.Context, key string, window time.Duration) (int, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    IsBlocked(ctx context.Context, key string) (bool, error)
    GetMaxReqToken(ctx context.Context, key string, defaultValue int) int
}
```

### Trocando a estratégia de persistência

Implemente a interface acima e troque **uma linha** no `cmd/server/main.go`:

```go
// storage := storages.NewRedisStorage(redisDB)
storage := storages.NewMemoryStorage() // ou qualquer outra implementação
```

O repositório já traz duas implementações: `RedisStorage` (produção; contadores com TTL via `INCR` + `EXPIRE NX` atômicos, bloqueio via chave com TTL) e `MemoryStorage` (testes/execução local sem Redis).

> Nota: o Redis precisa ser **7+** (o compose já pina `redis:8-alpine`), pois o `Increment` usa a opção `NX` do `EXPIRE`.

## Testes

- `internal/rateLimiter` — lógica de negócio com a estratégia em memória: limite por IP, contadores independentes, **precedência Token > IP**, limite específico por token, bloqueio persistindo após a janela e expirando após `RL_BLOCK_DURATION`.
- `pkg/Middlewares` — status `429` com corpo **byte a byte**, leitura do header `API_KEY`, `500` em falha do storage e rejeição de `X-Forwarded-For` forjado.
- `internal/Storages` — `RedisStorage` contra miniredis: contagem, expiração da janela, bloqueio por TTL e o contrato da chave `rate_limiter:maxreqtoken:<TOKEN>`.
