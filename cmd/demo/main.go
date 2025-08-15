package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"rate-limiter/internal/middleware"
	"rate-limiter/internal/ratelimiter"
)

// MemoryStorage implementa Storage usando memória local (apenas para demo)
type MemoryStorage struct {
	counts  map[string]CountData
	blocked map[string]time.Time
}

type CountData struct {
	Count  int
	Expiry time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counts:  make(map[string]CountData),
		blocked: make(map[string]time.Time),
	}
}

func (m *MemoryStorage) Get(ctx context.Context, key string) (int, error) {
	data, exists := m.counts[key]
	if !exists || time.Now().After(data.Expiry) {
		return 0, nil
	}
	return data.Count, nil
}

func (m *MemoryStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	now := time.Now()
	data, exists := m.counts[key]

	if !exists || now.After(data.Expiry) {
		data = CountData{Count: 0, Expiry: now.Add(window)}
	}

	data.Count++
	m.counts[key] = data

	return data.Count, nil
}

func (m *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	blockTime, exists := m.blocked[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(blockTime) {
		delete(m.blocked, key)
		return false, nil
	}

	return true, nil
}

func (m *MemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	m.blocked[key] = time.Now().Add(duration)
	return nil
}

func (m *MemoryStorage) Reset(ctx context.Context, key string) error {
	delete(m.counts, key)
	return nil
}

func (m *MemoryStorage) Close() error {
	return nil
}

func main() {
	fmt.Println("=== Demo Rate Limiter (Usando Memória) ===")

	// Configurar storage em memória
	memStorage := NewMemoryStorage()

	// Configurar rate limiter
	config := ratelimiter.Config{
		DefaultIPLimit:    3, // Limite baixo para demo
		DefaultTokenLimit: 10,
		BlockDuration:     10 * time.Second, // Bloqueio curto para demo
		RequestWindow:     time.Second,
		TokenLimits: map[string]int{
			"premium": 15,
			"basic":   5,
		},
	}

	rateLimiter := ratelimiter.NewRateLimiter(memStorage, config)
	middleware := middleware.NewRateLimitMiddleware(rateLimiter)

	// Handlers
	homeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"message":   "Bem-vindo ao Demo Rate Limiter!",
			"timestamp": time.Now().Format(time.RFC3339),
			"ip":        r.RemoteAddr,
		}

		if apiKey := r.Header.Get("API_KEY"); apiKey != "" {
			response["api_key"] = apiKey
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Configurar rotas
	mux := http.NewServeMux()
	mux.Handle("/", middleware.Handler(homeHandler))
	mux.Handle("/info", middleware.Handler(middleware.InfoHandler()))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Iniciar servidor
	fmt.Println("Configuração:")
	fmt.Printf("- Rate Limit por IP: %d req/s\n", config.DefaultIPLimit)
	fmt.Printf("- Rate Limit padrão por Token: %d req/s\n", config.DefaultTokenLimit)
	fmt.Printf("- Tokens especiais: premium=%d req/s, basic=%d req/s\n",
		config.TokenLimits["premium"], config.TokenLimits["basic"])
	fmt.Printf("- Bloqueio: %v\n", config.BlockDuration)
	fmt.Println()
	fmt.Println("Servidor rodando em http://localhost:8080")
	fmt.Println("Endpoints:")
	fmt.Println("  GET / - Endpoint principal (rate limited)")
	fmt.Println("  GET /info - Informações do rate limit")
	fmt.Println("  GET /health - Health check (sem rate limit)")
	fmt.Println()
	fmt.Println("Para testar com tokens:")
	fmt.Println("  curl -H \"API_KEY: premium\" http://localhost:8080/")
	fmt.Println("  curl -H \"API_KEY: basic\" http://localhost:8080/")
	fmt.Println()
	fmt.Println("Pressione Ctrl+C para parar")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Printf("Erro: %v\n", err)
	}
}
