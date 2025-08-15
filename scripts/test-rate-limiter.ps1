# Script PowerShell para testar o rate limiter
# Certifique-se de que o servidor está rodando na porta 8080

Write-Host "=== Testando Rate Limiter ===" -ForegroundColor Green
Write-Host ""

$baseUrl = "http://localhost:8080"

Write-Host "1. Testando requisições normais (sem token):" -ForegroundColor Yellow
Write-Host "Fazendo 15 requisições rápidas..."

for ($i = 1; $i -le 15; $i++) {
    try {
        $response = Invoke-WebRequest -Uri $baseUrl -Method GET -UseBasicParsing
        Write-Host "Requisição $i`: HTTP_$($response.StatusCode)" -ForegroundColor Green
    }
    catch {
        $statusCode = $_.Exception.Response.StatusCode.value__
        Write-Host "Requisição $i`: HTTP_$statusCode" -ForegroundColor Red
    }
    Start-Sleep -Milliseconds 100
}

Write-Host ""
Write-Host "2. Testando com token abc123 (limite: 50 req/s):" -ForegroundColor Yellow

$headers = @{
    "API_KEY" = "abc123"
}

for ($i = 1; $i -le 8; $i++) {
    try {
        $response = Invoke-WebRequest -Uri $baseUrl -Method GET -Headers $headers -UseBasicParsing
        Write-Host "Requisição com token $i`: HTTP_$($response.StatusCode)" -ForegroundColor Green
    }
    catch {
        $statusCode = $_.Exception.Response.StatusCode.value__
        Write-Host "Requisição com token $i`: HTTP_$statusCode" -ForegroundColor Red
    }
    Start-Sleep -Milliseconds 100
}

Write-Host ""
Write-Host "3. Verificando informações do rate limit:" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/rate-limit-info" -Method GET -UseBasicParsing
    $response.Content | ConvertFrom-Json | ConvertTo-Json -Depth 3
}
catch {
    Write-Host "Erro ao acessar rate-limit-info: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host "4. Testando endpoint de saúde (sem rate limiting):" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/health" -Method GET -UseBasicParsing
    $response.Content | ConvertFrom-Json | ConvertTo-Json -Depth 3
}
catch {
    Write-Host "Erro ao acessar health: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host "=== Teste Concluído ===" -ForegroundColor Green
