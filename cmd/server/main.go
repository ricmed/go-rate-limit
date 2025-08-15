package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rate-limiter/internal/config"
	"rate-limiter/internal/middleware"
	"rate-limiter/internal/ratelimiter"
	"rate-limiter/internal/storage"
)

func main() {
	// Carrega as configurações
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar configurações: %v", err)
	}

	// Valida as configurações
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuração inválida: %v", err)
	}

	// Imprime as configurações
	cfg.Print()

	// Inicializa o storage Redis
	redisStorage, err := storage.NewRedisStorage(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("Erro ao conectar com Redis: %v", err)
	}
	defer redisStorage.Close()

	// Configura o rate limiter
	rateLimiterConfig := ratelimiter.Config{
		DefaultIPLimit:    cfg.RateLimitPerIP,
		DefaultTokenLimit: cfg.RateLimitPerToken,
		BlockDuration:     cfg.GetBlockDuration(),
		RequestWindow:     cfg.GetRequestWindow(),
		TokenLimits:       cfg.TokenLimits,
	}

	// Cria o rate limiter
	rateLimiter := ratelimiter.NewRateLimiter(redisStorage, rateLimiterConfig)

	// Cria o middleware
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(rateLimiter)

	// Configura as rotas
	mux := http.NewServeMux()

	// Rota principal protegida por rate limiting
	mux.Handle("/", rateLimitMiddleware.Handler(http.HandlerFunc(homeHandler)))

	// Rota de informações do rate limit (também protegida)
	mux.Handle("/rate-limit-info", rateLimitMiddleware.Handler(rateLimitMiddleware.InfoHandler()))

	// Rota de status (sem rate limiting)
	mux.HandleFunc("/health", healthHandler)

	// Rota de exemplo que simula diferentes cargas
	mux.Handle("/api/data", rateLimitMiddleware.Handler(http.HandlerFunc(dataHandler)))

	// Configura o servidor
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Inicia o servidor em uma goroutine
	go func() {
		fmt.Printf("Servidor iniciado na porta %s\n", cfg.ServerPort)
		fmt.Println("Rotas disponíveis:")
		fmt.Println("  GET / - Página inicial (com rate limiting)")
		fmt.Println("  GET /rate-limit-info - Informações do rate limit")
		fmt.Println("  GET /health - Status do servidor")
		fmt.Println("  GET /api/data - Endpoint de exemplo com dados")
		fmt.Println("\nPara testar com token, use o header: API_KEY: <seu_token>")
		fmt.Printf("Tokens configurados: %v\n", cfg.TokenLimits)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro ao iniciar servidor: %v", err)
		}
	}()

	// Configura graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Desligando servidor...")

	// Cria um contexto com timeout para o shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Desliga o servidor graciosamente
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Erro ao desligar servidor: %v", err)
	}

	fmt.Println("Servidor desligado com sucesso")
}

// homeHandler é o handler da página inicial
func homeHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"message":    "Bem-vindo ao Rate Limiter!",
		"timestamp":  time.Now().Format(time.RFC3339),
		"method":     r.Method,
		"path":       r.URL.Path,
		"ip":         r.RemoteAddr,
		"user_agent": r.UserAgent(),
	}

	// Verifica se há API key
	if apiKey := r.Header.Get("API_KEY"); apiKey != "" {
		response["api_key"] = apiKey
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// healthHandler verifica a saúde do servidor
func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// dataHandler simula um endpoint que retorna dados
func dataHandler(w http.ResponseWriter, r *http.Request) {
	// Simula algum processamento
	time.Sleep(100 * time.Millisecond)

	data := map[string]interface{}{
		"data": []map[string]interface{}{
			{"id": 1, "name": "Item 1", "value": 100.50},
			{"id": 2, "name": "Item 2", "value": 250.75},
			{"id": 3, "name": "Item 3", "value": 50.25},
		},
		"total_items": 3,
		"timestamp":   time.Now().Format(time.RFC3339),
		"request_id":  fmt.Sprintf("req_%d", time.Now().UnixNano()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
