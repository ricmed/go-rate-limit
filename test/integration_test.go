package test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"rate-limiter/internal/config"
	"rate-limiter/internal/middleware"
	"rate-limiter/internal/ratelimiter"
	"rate-limiter/internal/storage"
)

// Teste de integração completo
func TestRateLimiter_Integration(t *testing.T) {
	// Pula se Redis não estiver disponível
	redisStorage, err := storage.NewRedisStorage("localhost:6379", "", 2) // DB 2 para testes
	if err != nil {
		t.Skip("Redis não disponível para testes de integração")
	}
	defer redisStorage.Close()

	// Configuração de teste
	config := ratelimiter.Config{
		DefaultIPLimit:    3, // Limite baixo para facilitar teste
		DefaultTokenLimit: 5,
		BlockDuration:     2 * time.Second, // Bloqueio curto para teste
		RequestWindow:     time.Second,
		TokenLimits: map[string]int{
			"special_token": 10,
		},
	}

	rateLimiter := ratelimiter.NewRateLimiter(redisStorage, config)
	middleware := middleware.NewRateLimitMiddleware(rateLimiter)

	// Handler de teste
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	handler := middleware.Handler(testHandler)

	t.Run("Rate limiting por IP", func(t *testing.T) {
		// Limpa qualquer estado anterior
		rateLimiter.Reset(nil, "ip:192.168.1.100")

		// Primeira requisição - deve passar
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.100:12345"
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Segunda requisição - deve passar
		req = httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.100:12345"
		rr = httptest.NewRecorder()

		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Terceira requisição - deve passar
		req = httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.100:12345"
		rr = httptest.NewRecorder()

		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Quarta requisição - deve ser bloqueada
		req = httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.100:12345"
		rr = httptest.NewRecorder()

		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusTooManyRequests, rr.Code)

		// Verifica resposta de erro
		var errorResp map[string]interface{}
		err := json.NewDecoder(rr.Body).Decode(&errorResp)
		require.NoError(t, err)
		assert.Contains(t, errorResp["message"], "maximum number of requests")

		// Verifica headers
		assert.NotEmpty(t, rr.Header().Get("Retry-After"))
		assert.Equal(t, "0", rr.Header().Get("X-RateLimit-Remaining"))
	})

	t.Run("Rate limiting por token com precedência", func(t *testing.T) {
		// Usa o mesmo IP, mas com token que tem limite maior
		rateLimiter.Reset(nil, "token:special_token")

		for i := 0; i < 6; i++ { // 6 requisições, deve passar pois token tem limite 10
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.100:12345"
			req.Header.Set("API_KEY", "special_token")
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)
			assert.Equal(t, http.StatusOK, rr.Code, "Requisição %d falhou", i+1)
		}
	})

	t.Run("Diferentes IPs não interferem entre si", func(t *testing.T) {
		// IP 1 faz suas requisições
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.200:12345"
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)
			assert.Equal(t, http.StatusOK, rr.Code)
		}

		// IP 2 também deve conseguir fazer suas requisições
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.201:12345"
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)
			assert.Equal(t, http.StatusOK, rr.Code)
		}
	})

	t.Run("Headers X-Forwarded-For são respeitados", func(t *testing.T) {
		// Requisições do mesmo IP real, através de proxy
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "10.0.0.1:12345" // IP do proxy
			req.Header.Set("X-Forwarded-For", "203.0.113.50")
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)
			assert.Equal(t, http.StatusOK, rr.Code)
		}

		// Quarta requisição deve ser bloqueada
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "10.0.0.1:12345"
		req.Header.Set("X-Forwarded-For", "203.0.113.50")
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	})
}

func TestRateLimiter_LoadTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Pulando teste de carga em modo short")
	}

	redisStorage, err := storage.NewRedisStorage("localhost:6379", "", 3) // DB 3 para testes
	if err != nil {
		t.Skip("Redis não disponível para testes de carga")
	}
	defer redisStorage.Close()

	config := ratelimiter.Config{
		DefaultIPLimit:    100, // Limite mais alto para teste de carga
		DefaultTokenLimit: 1000,
		BlockDuration:     time.Second,
		RequestWindow:     time.Second,
		TokenLimits:       make(map[string]int),
	}

	rateLimiter := ratelimiter.NewRateLimiter(redisStorage, config)
	middleware := middleware.NewRateLimitMiddleware(rateLimiter)

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware.Handler(testHandler)

	t.Run("Múltiplas requisições simultâneas", func(t *testing.T) {
		numRequests := 50
		results := make(chan int, numRequests)

		// Dispara requisições em paralelo
		for i := 0; i < numRequests; i++ {
			go func(id int) {
				req := httptest.NewRequest("GET", "/test", nil)
				req.RemoteAddr = fmt.Sprintf("192.168.2.%d:12345", id) // IPs diferentes
				rr := httptest.NewRecorder()

				handler.ServeHTTP(rr, req)
				results <- rr.Code
			}(i)
		}

		// Coleta resultados
		okCount := 0
		for i := 0; i < numRequests; i++ {
			code := <-results
			if code == http.StatusOK {
				okCount++
			}
		}

		// Todas devem passar pois são IPs diferentes
		assert.Equal(t, numRequests, okCount)
	})
}

func TestConfig_Integration(t *testing.T) {
	t.Run("Carregamento completo de configuração", func(t *testing.T) {
		// Simula variáveis de ambiente
		originalRedisAddr := ""
		if addr := getEnvBackup("REDIS_ADDR"); addr != "" {
			originalRedisAddr = addr
		}

		defer func() {
			if originalRedisAddr != "" {
				setEnvRestore("REDIS_ADDR", originalRedisAddr)
			}
		}()

		// Testa carregamento
		cfg, err := config.Load()
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())

		// Verifica durações
		assert.Greater(t, cfg.GetBlockDuration(), time.Duration(0))
		assert.Greater(t, cfg.GetRequestWindow(), time.Duration(0))
	})
}

// Helpers para backup/restore de env vars
func getEnvBackup(key string) string {
	// Implementação simplificada para testes
	return ""
}

func setEnvRestore(key, value string) {
	// Implementação simplificada para testes
}
