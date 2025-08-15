package ratelimiter

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"rate-limiter/internal/storage"
)

// RateLimiter é responsável por controlar o rate limiting
type RateLimiter struct {
	storage           storage.Storage
	defaultIPLimit    int
	defaultTokenLimit int
	blockDuration     time.Duration
	requestWindow     time.Duration
	tokenLimits       map[string]int
}

// Config contém as configurações do rate limiter
type Config struct {
	DefaultIPLimit    int
	DefaultTokenLimit int
	BlockDuration     time.Duration
	RequestWindow     time.Duration
	TokenLimits       map[string]int
}

// Result representa o resultado de uma verificação de rate limit
type Result struct {
	Allowed    bool
	Remaining  int
	ResetTime  time.Time
	RetryAfter time.Duration
}

// NewRateLimiter cria uma nova instância do RateLimiter
func NewRateLimiter(storage storage.Storage, config Config) *RateLimiter {
	if config.TokenLimits == nil {
		config.TokenLimits = make(map[string]int)
	}

	return &RateLimiter{
		storage:           storage,
		defaultIPLimit:    config.DefaultIPLimit,
		defaultTokenLimit: config.DefaultTokenLimit,
		blockDuration:     config.BlockDuration,
		requestWindow:     config.RequestWindow,
		tokenLimits:       config.TokenLimits,
	}
}

// CheckIP verifica se um IP pode fazer uma requisição
func (rl *RateLimiter) CheckIP(ctx context.Context, ip string) (*Result, error) {
	// Normaliza o IP (remove porta se presente)
	cleanIP := rl.normalizeIP(ip)
	key := fmt.Sprintf("ip:%s", cleanIP)

	return rl.check(ctx, key, rl.defaultIPLimit)
}

// CheckToken verifica se um token pode fazer uma requisição
func (rl *RateLimiter) CheckToken(ctx context.Context, token string) (*Result, error) {
	key := fmt.Sprintf("token:%s", token)

	// Obtém o limite específico do token ou usa o padrão
	limit := rl.defaultTokenLimit
	if tokenLimit, exists := rl.tokenLimits[token]; exists {
		limit = tokenLimit
	}

	return rl.check(ctx, key, limit)
}

// check executa a lógica de verificação de rate limit
func (rl *RateLimiter) check(ctx context.Context, key string, limit int) (*Result, error) {
	// Verifica se a chave está bloqueada
	isBlocked, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("erro ao verificar bloqueio: %w", err)
	}

	if isBlocked {
		return &Result{
			Allowed:    false,
			Remaining:  0,
			ResetTime:  time.Now().Add(rl.blockDuration),
			RetryAfter: rl.blockDuration,
		}, nil
	}

	// Incrementa o contador
	currentCount, err := rl.storage.Increment(ctx, key, rl.requestWindow)
	if err != nil {
		return nil, fmt.Errorf("erro ao incrementar contador: %w", err)
	}

	// Verifica se excedeu o limite
	if currentCount > limit {
		// Bloqueia a chave
		if err := rl.storage.Block(ctx, key, rl.blockDuration); err != nil {
			return nil, fmt.Errorf("erro ao bloquear chave: %w", err)
		}

		return &Result{
			Allowed:    false,
			Remaining:  0,
			ResetTime:  time.Now().Add(rl.blockDuration),
			RetryAfter: rl.blockDuration,
		}, nil
	}

	// Requisição permitida
	remaining := limit - currentCount
	if remaining < 0 {
		remaining = 0
	}

	return &Result{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: time.Now().Add(rl.requestWindow),
	}, nil
}

// normalizeIP remove a porta do endereço IP se presente
func (rl *RateLimiter) normalizeIP(address string) string {
	// Se contém ":", pode ser IPv6 ou IPv4 com porta
	if strings.Contains(address, ":") {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			// Se não conseguir fazer split, assume que é IPv6 puro
			return address
		}
		return host
	}
	return address
}

// Reset reseta o contador para uma chave específica
func (rl *RateLimiter) Reset(ctx context.Context, key string) error {
	return rl.storage.Reset(ctx, key)
}

// Close fecha as conexões do rate limiter
func (rl *RateLimiter) Close() error {
	return rl.storage.Close()
}

// UpdateTokenLimit atualiza o limite de um token específico
func (rl *RateLimiter) UpdateTokenLimit(token string, limit int) {
	rl.tokenLimits[token] = limit
}

// RemoveTokenLimit remove a configuração específica de um token
func (rl *RateLimiter) RemoveTokenLimit(token string) {
	delete(rl.tokenLimits, token)
}
