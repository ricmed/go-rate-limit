package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config representa a configuração da aplicação
type Config struct {
	// Redis Configuration
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// Rate Limiting Configuration
	RateLimitPerIP       int
	RateLimitPerToken    int
	BlockDurationSeconds int
	RequestWindowSeconds int

	// Token specific limits
	TokenLimits map[string]int

	// Server Configuration
	ServerPort string
}

// Load carrega as configurações das variáveis de ambiente
func Load() (*Config, error) {
	// Tenta carregar o arquivo .env se existir
	if err := godotenv.Load(); err != nil {
		// Não é um erro crítico se o arquivo .env não existir
		fmt.Println("Aviso: arquivo .env não encontrado, usando apenas variáveis de ambiente")
	}

	config := &Config{
		TokenLimits: make(map[string]int),
	}

	// Redis Configuration
	config.RedisAddr = getEnv("REDIS_ADDR", "localhost:6379")
	config.RedisPassword = getEnv("REDIS_PASSWORD", "")

	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return nil, fmt.Errorf("REDIS_DB deve ser um número válido: %w", err)
	}
	config.RedisDB = redisDB

	// Rate Limiting Configuration
	rateLimitPerIP, err := strconv.Atoi(getEnv("RATE_LIMIT_PER_IP", "10"))
	if err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_PER_IP deve ser um número válido: %w", err)
	}
	config.RateLimitPerIP = rateLimitPerIP

	rateLimitPerToken, err := strconv.Atoi(getEnv("RATE_LIMIT_PER_TOKEN", "100"))
	if err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_PER_TOKEN deve ser um número válido: %w", err)
	}
	config.RateLimitPerToken = rateLimitPerToken

	blockDuration, err := strconv.Atoi(getEnv("BLOCK_DURATION_SECONDS", "300"))
	if err != nil {
		return nil, fmt.Errorf("BLOCK_DURATION_SECONDS deve ser um número válido: %w", err)
	}
	config.BlockDurationSeconds = blockDuration

	requestWindow, err := strconv.Atoi(getEnv("REQUEST_WINDOW_SECONDS", "1"))
	if err != nil {
		return nil, fmt.Errorf("REQUEST_WINDOW_SECONDS deve ser um número válido: %w", err)
	}
	config.RequestWindowSeconds = requestWindow

	// Server Configuration
	config.ServerPort = getEnv("SERVER_PORT", "8080")

	// Token specific limits (TOKEN_<name>=<limit>)
	config.TokenLimits = loadTokenLimits()

	return config, nil
}

// getEnv obtém uma variável de ambiente ou retorna um valor padrão
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loadTokenLimits carrega limites específicos de tokens das variáveis de ambiente
func loadTokenLimits() map[string]int {
	tokenLimits := make(map[string]int)

	// Itera sobre todas as variáveis de ambiente
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// Verifica se é uma configuração de token (TOKEN_<name>)
		if strings.HasPrefix(key, "TOKEN_") {
			tokenName := strings.TrimPrefix(key, "TOKEN_")
			if tokenName == "" {
				continue
			}

			// Converte o valor para int
			limit, err := strconv.Atoi(value)
			if err != nil {
				fmt.Printf("Aviso: valor inválido para %s: %s\n", key, value)
				continue
			}

			tokenLimits[tokenName] = limit
		}
	}

	return tokenLimits
}

// GetBlockDuration retorna a duração do bloqueio
func (c *Config) GetBlockDuration() time.Duration {
	return time.Duration(c.BlockDurationSeconds) * time.Second
}

// GetRequestWindow retorna a janela de requisições
func (c *Config) GetRequestWindow() time.Duration {
	return time.Duration(c.RequestWindowSeconds) * time.Second
}

// Validate valida as configurações
func (c *Config) Validate() error {
	if c.RateLimitPerIP <= 0 {
		return fmt.Errorf("RATE_LIMIT_PER_IP deve ser maior que zero")
	}

	if c.RateLimitPerToken <= 0 {
		return fmt.Errorf("RATE_LIMIT_PER_TOKEN deve ser maior que zero")
	}

	if c.BlockDurationSeconds <= 0 {
		return fmt.Errorf("BLOCK_DURATION_SECONDS deve ser maior que zero")
	}

	if c.RequestWindowSeconds <= 0 {
		return fmt.Errorf("REQUEST_WINDOW_SECONDS deve ser maior que zero")
	}

	if c.RedisAddr == "" {
		return fmt.Errorf("REDIS_ADDR não pode estar vazio")
	}

	return nil
}

// Print imprime as configurações (útil para debugging)
func (c *Config) Print() {
	fmt.Println("=== Configurações do Rate Limiter ===")
	fmt.Printf("Redis Address: %s\n", c.RedisAddr)
	fmt.Printf("Redis DB: %d\n", c.RedisDB)
	fmt.Printf("Rate Limit por IP: %d req/s\n", c.RateLimitPerIP)
	fmt.Printf("Rate Limit por Token: %d req/s\n", c.RateLimitPerToken)
	fmt.Printf("Duração do Bloqueio: %d segundos\n", c.BlockDurationSeconds)
	fmt.Printf("Janela de Requisições: %d segundos\n", c.RequestWindowSeconds)
	fmt.Printf("Porta do Servidor: %s\n", c.ServerPort)

	if len(c.TokenLimits) > 0 {
		fmt.Println("Limites Específicos de Tokens:")
		for token, limit := range c.TokenLimits {
			fmt.Printf("  %s: %d req/s\n", token, limit)
		}
	}
	fmt.Println("=====================================")
}
