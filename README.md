# Rate Limiter em Go

Um rate limiter robusto e configurável implementado em Go que pode controlar o tráfego de requisições baseado em endereço IP ou token de acesso.

## 🎯 Características

- **Rate limiting por IP**: Controla requisições baseado no endereço IP do cliente
- **Rate limiting por Token**: Controla requisições baseado em tokens de API únicos
- **Precedência de Token**: Limites de token sobrepõem limites de IP
- **Middleware HTTP**: Integração fácil com aplicações web
- **Storage estratégico**: Interface plugável com implementação Redis
- **Configuração flexível**: Via variáveis de ambiente ou arquivo `.env`
- **Bloqueio temporário**: IPs/tokens são bloqueados quando excedem o limite
- **Headers informativos**: Retorna informações sobre rate limiting
- **Graceful shutdown**: Desligamento seguro da aplicação
- **Testes abrangentes**: Testes unitários e de integração

## 🚀 Quick Start

### Usando Docker Compose (Recomendado)

```bash
# Clone o repositório
git clone <repo-url>
cd rate-limiter

# Execute com Docker Compose
docker-compose up --build
```

O servidor estará rodando em `http://localhost:8080`

### Execução Local

```bash
# Certifique-se que o Redis está rodando
docker run -d --name redis -p 6379:6379 redis:7-alpine

# Instale as dependências
go mod download

# Execute a aplicação
go run cmd/server/main.go
```

## ⚙️ Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto ou configure as variáveis de ambiente:

```env
# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Rate Limiting Configuration
RATE_LIMIT_PER_IP=10              # Requisições por segundo por IP
RATE_LIMIT_PER_TOKEN=100          # Requisições por segundo por token (padrão)
BLOCK_DURATION_SECONDS=300        # Tempo de bloqueio em segundos (5 minutos)
REQUEST_WINDOW_SECONDS=1          # Janela de tempo para contagem

# Token Configuration (tokens específicos com seus limites)
TOKEN_abc123=50                   # Token 'abc123' pode fazer 50 req/s
TOKEN_xyz789=200                  # Token 'xyz789' pode fazer 200 req/s

# Server Configuration
SERVER_PORT=8080
```

### Configurações Padrão

| Configuração | Valor Padrão | Descrição |
|-------------|-------------|-----------|
| `RATE_LIMIT_PER_IP` | 10 | Limite de requisições por segundo por IP |
| `RATE_LIMIT_PER_TOKEN` | 100 | Limite padrão de requisições por segundo por token |
| `BLOCK_DURATION_SECONDS` | 300 | Tempo de bloqueio em segundos |
| `REQUEST_WINDOW_SECONDS` | 1 | Janela de tempo para contagem de requisições |
| `REDIS_ADDR` | localhost:6379 | Endereço do Redis |
| `SERVER_PORT` | 8080 | Porta do servidor web |

## 📖 Como Usar

### Fazendo Requisições

#### Requisição Normal (limitada por IP):
```bash
curl http://localhost:8080/
```

#### Requisição com Token de API:
```bash
curl -H "API_KEY: abc123" http://localhost:8080/
```

#### Verificando Status do Rate Limit:
```bash
curl http://localhost:8080/rate-limit-info
```

### Endpoints Disponíveis

| Endpoint | Método | Descrição | Rate Limited |
|----------|--------|-----------|--------------|
| `/` | GET | Página inicial | ✅ |
| `/api/data` | GET | Endpoint de exemplo com dados | ✅ |
| `/rate-limit-info` | GET | Informações sobre o rate limit atual | ✅ |
| `/health` | GET | Status de saúde do servidor | ❌ |

### Headers de Resposta

Quando o rate limiting está ativo, os seguintes headers são incluídos:

- `X-RateLimit-Remaining`: Número de requisições restantes
- `X-RateLimit-Reset`: Timestamp Unix quando o limite é resetado
- `Retry-After`: Segundos para aguardar antes de tentar novamente (quando bloqueado)

### Resposta de Rate Limit Excedido

Quando o limite é excedido, a resposta é:

```json
{
  "message": "you have reached the maximum number of requests or actions allowed within a certain time frame",
  "error": "rate_limit_exceeded"
}
```

Status HTTP: `429 Too Many Requests`

## 🏗️ Arquitetura

### Estrutura do Projeto

```
rate-limiter/
├── cmd/
│   └── server/           # Aplicação principal
├── internal/
│   ├── config/          # Configuração da aplicação
│   ├── middleware/      # Middleware HTTP
│   ├── ratelimiter/     # Lógica core do rate limiter
│   └── storage/         # Estratégias de persistência
├── test/                # Testes de integração
├── docker-compose.yml   # Configuração Docker
├── Dockerfile          # Build da aplicação
├── Makefile           # Comandos úteis
└── README.md          # Esta documentação
```

### Componentes Principais

#### 1. Storage Strategy (Padrão Strategy)
Interface que permite trocar facilmente o mecanismo de persistência:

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

#### 2. Rate Limiter Core
Contém a lógica principal de rate limiting, separada do middleware:

- Normalização de IPs
- Verificação de limites por IP e token
- Aplicação de precedência (token > IP)
- Gerenciamento de bloqueios

#### 3. HTTP Middleware
Middleware que se integra facilmente com qualquer aplicação HTTP:

- Extração de IP do cliente (com suporte a proxies)
- Verificação de tokens de API
- Aplicação de rate limiting
- Retorno de headers informativos

## 🧪 Testes

### Executar Todos os Testes

```bash
make test
```

### Testes Unitários

```bash
make test-unit
```

### Testes de Integração

```bash
# Requer Redis rodando
make setup-redis
make test-integration
```

### Coverage

```bash
make test-coverage
```

### Testes de Carga

```bash
# Com servidor rodando
make load-test
make load-test-with-token
```

## 🔧 Desenvolvimento

### Comandos Úteis

```bash
# Build da aplicação
make build

# Executar localmente
make run

# Executar com configuração personalizada
make run-with-env

# Formatar código
make fmt

# Linter
make lint

# Demo interativo
make demo

# Limpar artifacts
make clean
```

### Exemplo de Uso Programático

```go
package main

import (
    "context"
    "time"
    
    "rate-limiter/internal/storage"
    "rate-limiter/internal/ratelimiter"
    "rate-limiter/internal/middleware"
)

func main() {
    // Configurar storage
    storage, _ := storage.NewRedisStorage("localhost:6379", "", 0)
    
    // Configurar rate limiter
    config := ratelimiter.Config{
        DefaultIPLimit:    10,
        DefaultTokenLimit: 100,
        BlockDuration:     5 * time.Minute,
        RequestWindow:     time.Second,
        TokenLimits: map[string]int{
            "premium_token": 1000,
        },
    }
    
    rateLimiter := ratelimiter.NewRateLimiter(storage, config)
    
    // Usar como middleware
    middleware := middleware.NewRateLimitMiddleware(rateLimiter)
    
    // Aplicar em handlers HTTP
    http.Handle("/api", middleware.Handler(apiHandler))
}
```

## 🧠 Algoritmo de Rate Limiting

### Sliding Window Counter

O rate limiter utiliza um algoritmo de sliding window counter com as seguintes características:

1. **Contagem por Janela**: Cada IP/token tem um contador que é incrementado a cada requisição
2. **Expiração**: O contador expira após a janela de tempo configurada
3. **Verificação de Limite**: Se o contador excede o limite, a requisição é bloqueada
4. **Bloqueio Temporário**: IPs/tokens que excedem o limite são bloqueados pelo tempo configurado

### Precedência de Limitação

1. **Token de API**: Se presente, usa o limite específico do token ou o limite padrão de token
2. **Endereço IP**: Se não há token, usa o limite por IP
3. **Bloqueio**: Uma vez bloqueado, todas as requisições são rejeitadas até o período de bloqueio expirar

### Detecção de IP

O middleware detecta o IP real do cliente considerando:

1. Header `X-Forwarded-For` (primeiro IP da lista)
2. Header `X-Real-IP`
3. Header `X-Client-IP`
4. Header `CF-Connecting-IP` (Cloudflare)
5. `RemoteAddr` como fallback

## 🐳 Docker

### Build da Imagem

```bash
make docker-build
```

### Executar com Docker Compose

```bash
make docker-run
```

### Executar Testes no Docker

```bash
make docker-test
```

## 📊 Monitoramento e Observabilidade

### Logs

A aplicação gera logs estruturados mostrando:
- Configurações carregadas na inicialização
- Conexão com Redis
- Requisições bloqueadas
- Erros de conectividade

### Métricas

Headers de resposta fornecem métricas em tempo real:
- Requisições restantes
- Tempo de reset
- Tempo de retry

### Health Check

Endpoint `/health` fornece status da aplicação.

## 🚀 Deployment

### Variáveis de Ambiente de Produção

```env
REDIS_ADDR=redis-cluster:6379
REDIS_PASSWORD=your-secure-password
RATE_LIMIT_PER_IP=100
RATE_LIMIT_PER_TOKEN=1000
BLOCK_DURATION_SECONDS=600
```

### Considerações de Produção

1. **Redis Cluster**: Use Redis cluster para alta disponibilidade
2. **Load Balancer**: Configure adequadamente headers de IP em load balancers
3. **Monitoramento**: Monitore métricas de rate limiting
4. **Alertas**: Configure alertas para bloqueios excessivos
5. **Backup**: Configure backup dos dados do Redis se necessário

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🔍 Troubleshooting

### Redis não está conectando

```bash
# Verificar se Redis está rodando
docker ps | grep redis

# Verificar logs do Redis
docker logs redis-rate-limiter

# Testar conexão
redis-cli ping
```

### Rate limiting não está funcionando

1. Verificar configuração das variáveis de ambiente
2. Verificar logs da aplicação
3. Verificar conectividade com Redis
4. Verificar se os headers de IP estão sendo detectados corretamente

### Performance

Para melhor performance:
1. Use Redis em cluster
2. Configure adequadamente pools de conexão
3. Monitore latência das operações Redis
4. Considere usar cache local para tokens muito utilizados

## 📚 Referências

- [Redis Documentation](https://redis.io/documentation)
- [Go HTTP Server Best Practices](https://golang.org/doc/articles/wiki/)
- [Rate Limiting Patterns](https://cloud.google.com/architecture/rate-limiting-strategies-techniques)
