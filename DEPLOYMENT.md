# Guia de Deployment

Este documento descreve como fazer o deployment do Rate Limiter em diferentes ambientes.

## 🐳 Docker Compose (Recomendado)

### Desenvolvimento
```bash
# Clone o repositório
git clone <repo-url>
cd rate-limiter

# Inicie com Docker Compose
docker-compose up --build
```

### Produção
```bash
# Configurar variáveis de ambiente para produção
export REDIS_ADDR=redis-cluster:6379
export REDIS_PASSWORD=your-secure-password
export RATE_LIMIT_PER_IP=100
export RATE_LIMIT_PER_TOKEN=1000
export BLOCK_DURATION_SECONDS=600

# Deploy
docker-compose -f docker-compose.prod.yml up -d
```

## ☸️ Kubernetes

### ConfigMap
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: rate-limiter-config
data:
  REDIS_ADDR: "redis-service:6379"
  RATE_LIMIT_PER_IP: "100"
  RATE_LIMIT_PER_TOKEN: "1000"
  BLOCK_DURATION_SECONDS: "600"
  REQUEST_WINDOW_SECONDS: "1"
```

### Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rate-limiter
spec:
  replicas: 3
  selector:
    matchLabels:
      app: rate-limiter
  template:
    metadata:
      labels:
        app: rate-limiter
    spec:
      containers:
      - name: rate-limiter
        image: rate-limiter:latest
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: rate-limiter-config
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

### Service
```yaml
apiVersion: v1
kind: Service
metadata:
  name: rate-limiter-service
spec:
  selector:
    app: rate-limiter
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

## 🔧 Configuração de Produção

### Variáveis de Ambiente Críticas
```env
# Redis (obrigatório)
REDIS_ADDR=redis-cluster:6379
REDIS_PASSWORD=secure-password-here
REDIS_DB=0

# Rate Limiting
RATE_LIMIT_PER_IP=100
RATE_LIMIT_PER_TOKEN=1000
BLOCK_DURATION_SECONDS=600

# Tokens de produção
TOKEN_premium_api=5000
TOKEN_enterprise_api=10000
```

### Redis em Produção
- Use Redis Cluster para alta disponibilidade
- Configure autenticação com senha forte
- Configure backup automático
- Monitore memória e performance

### Load Balancer
Configure seu load balancer para preservar IPs reais:
```nginx
# Nginx
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

# HAProxy
option forwardfor
```

## 📊 Monitoramento

### Health Checks
```bash
# Verificar saúde da aplicação
curl http://your-domain/health

# Verificar métricas de rate limiting
curl http://your-domain/rate-limit-info
```

### Logs
A aplicação gera logs estruturados que podem ser coletados por:
- ELK Stack (Elasticsearch, Logstash, Kibana)
- Prometheus + Grafana
- CloudWatch (AWS)
- Google Cloud Logging

### Alertas Recomendados
- Redis conectividade
- Alto número de requisições bloqueadas
- Latência da aplicação
- Uso de memória Redis

## 🔒 Segurança

### Rede
- Use HTTPS em produção
- Configure firewall para Redis
- Limite acesso às portas necessárias

### Autenticação
- Configure senhas fortes para Redis
- Use tokens de API complexos
- Rotacione tokens regularmente

### Secrets Management
```yaml
# Kubernetes Secret
apiVersion: v1
kind: Secret
metadata:
  name: rate-limiter-secrets
type: Opaque
data:
  redis-password: <base64-encoded-password>
  api-tokens: <base64-encoded-token-config>
```

## 🚀 Escalabilidade

### Horizontal Scaling
- A aplicação é stateless e pode ser escalada horizontalmente
- Redis é o ponto central de state
- Use Redis Cluster para escalabilidade do storage

### Performance Tuning
```env
# Configurações para alta performance
REDIS_POOL_SIZE=20
REDIS_TIMEOUT=5s
REQUEST_WINDOW_SECONDS=1
```

### Exemplo de Scaling
```bash
# Kubernetes
kubectl scale deployment rate-limiter --replicas=10

# Docker Compose
docker-compose up --scale app=5
```

## 🔧 Troubleshooting

### Problemas Comuns

#### Redis não conecta
```bash
# Verificar conectividade
telnet redis-host 6379

# Verificar autenticação
redis-cli -h redis-host -a password ping
```

#### Rate limiting não funciona
1. Verificar configuração de IP headers no load balancer
2. Verificar logs da aplicação
3. Verificar conectividade com Redis

#### Performance ruim
1. Monitorar latência do Redis
2. Verificar pool de conexões
3. Analisar patterns de tráfego

### Comandos de Debug
```bash
# Logs detalhados
kubectl logs -f deployment/rate-limiter

# Conectar ao Redis
kubectl exec -it redis-pod -- redis-cli

# Verificar métricas
kubectl top pods
```
