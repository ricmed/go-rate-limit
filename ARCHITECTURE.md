# Arquitetura do Rate Limiter

Este documento descreve a arquitetura e design patterns utilizados no rate limiter.

## 🏗️ Visão Geral da Arquitetura

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│  Rate Limiter    │───▶│   Application   │
│                 │    │   Middleware     │    │    Handler      │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │   Rate Limiter   │
                       │      Core        │
                       └──────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │     Storage      │
                       │   (Interface)    │
                       └──────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │  Redis Storage   │
                       │ (Implementation) │
                       └──────────────────┘
```

## 📦 Estrutura de Packages

### `/cmd`
Contém os pontos de entrada da aplicação:
- `server/`: Aplicação principal com Redis
- `demo/`: Versão demo com storage em memória

### `/internal`
Código interno da aplicação:

#### `/internal/config`
- Carregamento de configurações
- Validação de parâmetros
- Gestão de variáveis de ambiente

#### `/internal/storage`
- Interface `Storage` (Strategy Pattern)
- Implementação Redis
- Implementações futuras (PostgreSQL, etc.)

#### `/internal/ratelimiter`
- Lógica core do rate limiting
- Algoritmos de contagem
- Gestão de bloqueios

#### `/internal/middleware`
- Middleware HTTP
- Extração de IP/Token
- Headers de resposta

## 🎨 Design Patterns Utilizados

### 1. Strategy Pattern
**Implementação**: `storage.Storage` interface

```go
type Storage interface {
    Get(ctx context.Context, key string) (int, error)
    Increment(ctx context.Context, key string, window time.Duration) (int, error)
    IsBlocked(ctx context.Context, key string) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    Reset(ctx context.Context, key string) error
    Close() error
}
```

**Benefícios**:
- Fácil troca de implementações (Redis ↔ PostgreSQL ↔ Memory)
- Testabilidade (mocks)
- Extensibilidade

### 2. Middleware Pattern
**Implementação**: HTTP middleware chain

```go
func (m *RateLimitMiddleware) Handler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Rate limiting logic
        if !allowed {
            http.Error(w, "Rate limited", 429)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

**Benefícios**:
- Separação de responsabilidades
- Reutilização
- Composabilidade

### 3. Dependency Injection
**Implementação**: Constructor injection

```go
func NewRateLimiter(storage Storage, config Config) *RateLimiter {
    return &RateLimiter{
        storage: storage,
        config:  config,
    }
}
```

**Benefícios**:
- Baixo acoplamento
- Testabilidade
- Flexibilidade

## 🔄 Fluxo de Dados

### 1. Requisição HTTP
```
1. Cliente faz requisição HTTP
2. Middleware extrai IP/Token
3. Normaliza IP (remove porta)
4. Determina chave de rate limiting
```

### 2. Verificação de Rate Limiting
```
1. Verifica se chave está bloqueada
2. Se bloqueada → retorna 429
3. Se não bloqueada → incrementa contador
4. Se contador > limite → bloqueia chave
5. Retorna resultado (permitido/negado)
```

### 3. Resposta HTTP
```
1. Define headers de rate limiting
2. Se negado → retorna 429 com JSON
3. Se permitido → chama próximo handler
```

## 🧮 Algoritmo de Rate Limiting

### Sliding Window Counter
O sistema utiliza um algoritmo de **Sliding Window Counter** com as seguintes características:

```
Janela de Tempo: 1 segundo (configurável)
┌─────────────────────────────────────────┐
│ T0    T1    T2    T3    T4    T5    T6  │
│ ▼     ▼     ▼     ▼     ▼     ▼     ▼   │
│ 1 --> 2 --> 3 --> 4 --> 5 --> X --> ?  │
└─────────────────────────────────────────┘
           Limite: 5 req/s
           Requisição 6 é bloqueada
```

### Implementação no Redis
```lua
-- Script Lua atômico
local key = KEYS[1]
local window = tonumber(ARGV[1])

local current = redis.call('GET', key)
if current == false then
    current = 0
else
    current = tonumber(current)
end

local new_count = current + 1
redis.call('SET', key, new_count)
redis.call('EXPIRE', key, window)

return new_count
```

## 🔑 Gestão de Chaves

### Formato das Chaves
```
Rate Limiting:
- IP: "rate_limit:count:ip:192.168.1.1"
- Token: "rate_limit:count:token:abc123"

Bloqueios:
- IP: "rate_limit:block:ip:192.168.1.1"
- Token: "rate_limit:block:token:abc123"
```

### TTL (Time To Live)
```
Contadores: TTL = REQUEST_WINDOW_SECONDS
Bloqueios: TTL = BLOCK_DURATION_SECONDS
```

## 🎯 Precedência de Limitação

### Ordem de Prioridade
1. **Token específico**: Se existe configuração para o token exato
2. **Token padrão**: Se existe token mas sem configuração específica
3. **IP**: Se não existe token

### Implementação
```go
func (rl *RateLimiter) determineLimit(token string) int {
    if token != "" {
        if limit, exists := rl.tokenLimits[token]; exists {
            return limit // 1. Token específico
        }
        return rl.defaultTokenLimit // 2. Token padrão
    }
    return rl.defaultIPLimit // 3. IP
}
```

## 🌐 Detecção de IP Real

### Headers Verificados (em ordem)
1. `X-Forwarded-For` (primeiro IP da lista)
2. `X-Real-IP`
3. `X-Client-IP`
4. `CF-Connecting-IP` (Cloudflare)
5. `RemoteAddr` (fallback)

### Normalização
```go
func normalizeIP(address string) string {
    if strings.Contains(address, ":") {
        host, _, err := net.SplitHostPort(address)
        if err != nil {
            return address // IPv6 sem porta
        }
        return host // Remove porta
    }
    return address // IPv4 simples
}
```

## 📊 Configuração Dinâmica

### Tokens Dinâmicos
```go
// Adicionar/atualizar limite de token
rateLimiter.UpdateTokenLimit("new_token", 1000)

// Remover limite específico
rateLimiter.RemoveTokenLimit("old_token")
```

### Variáveis de Ambiente
```env
# Tokens específicos
TOKEN_premium=5000
TOKEN_enterprise=10000
TOKEN_basic=100
```

## 🔒 Atomicidade e Concorrência

### Scripts Lua no Redis
```lua
-- Garantem operações atômicas
-- Evitam race conditions
-- Melhor performance (menos round trips)
```

### Concurrent Safety
- Rate limiter é thread-safe
- Redis handles concurrent operations
- Go routines podem usar a mesma instância

## 🚀 Performance Optimizations

### Connection Pooling
```go
client := redis.NewClient(&redis.Options{
    PoolSize:     20,
    MinIdleConns: 5,
})
```

### Batch Operations
- Scripts Lua reduzem latência
- Pipeline quando possível
- Context com timeout

### Memory Efficiency
- Keys com TTL automático
- Limpeza automática de dados expirados
- Estruturas de dados otimizadas

## 🧪 Testabilidade

### Mock Storage
```go
type MockStorage struct {
    counts  map[string]int
    blocked map[string]bool
}
```

### Unit Tests
- Testes isolados por componente
- Mocks para dependencies
- Coverage > 80%

### Integration Tests
- Testes com Redis real
- Cenários de carga
- Edge cases

## 🔮 Extensibilidade Futura

### Novos Storage Backends
```go
// PostgreSQL
type PostgreSQLStorage struct { ... }

// MongoDB
type MongoStorage struct { ... }

// DynamoDB
type DynamoDBStorage struct { ... }
```

### Novos Algoritmos
- Token Bucket
- Leaky Bucket
- Fixed Window Counter

### Métricas e Observabilidade
- Prometheus metrics
- Distributed tracing
- Custom middlewares
