#!/bin/bash

# Script para testar o rate limiter
# Certifique-se de que o servidor está rodando na porta 8080

echo "=== Testando Rate Limiter ==="
echo

BASE_URL="http://localhost:8080"

echo "1. Testando requisições normais (sem token):"
echo "Fazendo 15 requisições rápidas..."

for i in {1..15}; do
    response=$(curl -s -w "HTTP_%{http_code}" -o /dev/null $BASE_URL)
    echo "Requisição $i: $response"
    sleep 0.1
done

echo
echo "2. Testando com token abc123 (limite: 50 req/s):"

for i in {1..8}; do
    response=$(curl -s -w "HTTP_%{http_code}" -H "API_KEY: abc123" -o /dev/null $BASE_URL)
    echo "Requisição com token $i: $response"
    sleep 0.1
done

echo
echo "3. Verificando informações do rate limit:"
curl -s $BASE_URL/rate-limit-info | jq '.' 2>/dev/null || echo "jq não disponível, saída crua:"

echo
echo "4. Testando endpoint de saúde (sem rate limiting):"
curl -s $BASE_URL/health | jq '.' 2>/dev/null || echo "jq não disponível"

echo
echo "=== Teste Concluído ==="
