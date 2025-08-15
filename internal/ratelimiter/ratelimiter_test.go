package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockStorage é um mock simples da interface Storage para testes
type MockStorage struct {
	counts  map[string]int
	blocked map[string]bool
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		counts:  make(map[string]int),
		blocked: make(map[string]bool),
	}
}

func (m *MockStorage) Get(ctx context.Context, key string) (int, error) {
	return m.counts[key], nil
}

func (m *MockStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	m.counts[key]++
	return m.counts[key], nil
}

func (m *MockStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	return m.blocked[key], nil
}

func (m *MockStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	m.blocked[key] = true
	return nil
}

func (m *MockStorage) Reset(ctx context.Context, key string) error {
	delete(m.counts, key)
	return nil
}

func (m *MockStorage) Close() error {
	return nil
}

func TestRateLimiter_CheckIP(t *testing.T) {
	ctx := context.Background()
	mockStorage := NewMockStorage()

	config := Config{
		DefaultIPLimit:    5,
		DefaultTokenLimit: 100,
		BlockDuration:     5 * time.Minute,
		RequestWindow:     time.Second,
		TokenLimits:       make(map[string]int),
	}

	rateLimiter := NewRateLimiter(mockStorage, config)

	t.Run("IP não bloqueado e dentro do limite", func(t *testing.T) {
		ip := "192.168.1.1"

		// Simula 3 incrementos
		mockStorage.counts["ip:"+ip] = 2 // Já tinha 2, vai para 3

		result, err := rateLimiter.CheckIP(ctx, ip)

		require.NoError(t, err)
		assert.True(t, result.Allowed)
		assert.Equal(t, 2, result.Remaining) // 5 - 3 = 2
	})

	t.Run("IP excede limite e é bloqueado", func(t *testing.T) {
		ip := "192.168.1.2"

		// Simula que já tinha 5 requisições, vai para 6
		mockStorage.counts["ip:"+ip] = 5

		result, err := rateLimiter.CheckIP(ctx, ip)

		require.NoError(t, err)
		assert.False(t, result.Allowed)
		assert.Equal(t, 0, result.Remaining)
		assert.Equal(t, 5*time.Minute, result.RetryAfter)

		// Verifica se foi bloqueado
		assert.True(t, mockStorage.blocked["ip:"+ip])
	})

	t.Run("IP já bloqueado", func(t *testing.T) {
		ip := "192.168.1.3"

		// Marca como bloqueado
		mockStorage.blocked["ip:"+ip] = true

		result, err := rateLimiter.CheckIP(ctx, ip)

		require.NoError(t, err)
		assert.False(t, result.Allowed)
		assert.Equal(t, 0, result.Remaining)
		assert.Equal(t, 5*time.Minute, result.RetryAfter)
	})
}

func TestRateLimiter_CheckToken(t *testing.T) {
	ctx := context.Background()
	mockStorage := NewMockStorage()

	tokenLimits := map[string]int{
		"special_token": 50,
	}

	config := Config{
		DefaultIPLimit:    5,
		DefaultTokenLimit: 100,
		BlockDuration:     5 * time.Minute,
		RequestWindow:     time.Second,
		TokenLimits:       tokenLimits,
	}

	rateLimiter := NewRateLimiter(mockStorage, config)

	t.Run("Token com limite específico", func(t *testing.T) {
		token := "special_token"

		// Simula 24 requisições anteriores, vai para 25
		mockStorage.counts["token:"+token] = 24

		result, err := rateLimiter.CheckToken(ctx, token)

		require.NoError(t, err)
		assert.True(t, result.Allowed)
		assert.Equal(t, 25, result.Remaining) // 50 - 25 = 25
	})

	t.Run("Token usa limite padrão", func(t *testing.T) {
		token := "regular_token"

		// Simula 79 requisições anteriores, vai para 80
		mockStorage.counts["token:"+token] = 79

		result, err := rateLimiter.CheckToken(ctx, token)

		require.NoError(t, err)
		assert.True(t, result.Allowed)
		assert.Equal(t, 20, result.Remaining) // 100 - 80 = 20
	})
}

func TestRateLimiter_NormalizeIP(t *testing.T) {
	mockStorage := NewMockStorage()
	config := Config{}
	rateLimiter := NewRateLimiter(mockStorage, config)

	tests := []struct {
		input    string
		expected string
	}{
		{"192.168.1.1", "192.168.1.1"},
		{"192.168.1.1:8080", "192.168.1.1"},
		{"::1", "::1"},
		{"[::1]:8080", "::1"},
		{"localhost", "localhost"},
		{"localhost:3000", "localhost"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result := rateLimiter.normalizeIP(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRateLimiter_UpdateTokenLimit(t *testing.T) {
	mockStorage := NewMockStorage()
	config := Config{
		TokenLimits: make(map[string]int),
	}
	rateLimiter := NewRateLimiter(mockStorage, config)

	// Testa adição de novo token
	rateLimiter.UpdateTokenLimit("new_token", 200)
	assert.Equal(t, 200, rateLimiter.tokenLimits["new_token"])

	// Testa atualização de token existente
	rateLimiter.UpdateTokenLimit("new_token", 300)
	assert.Equal(t, 300, rateLimiter.tokenLimits["new_token"])
}

func TestRateLimiter_RemoveTokenLimit(t *testing.T) {
	mockStorage := NewMockStorage()
	config := Config{
		TokenLimits: map[string]int{
			"token_to_remove": 150,
		},
	}
	rateLimiter := NewRateLimiter(mockStorage, config)

	// Verifica que o token existe
	assert.Equal(t, 150, rateLimiter.tokenLimits["token_to_remove"])

	// Remove o token
	rateLimiter.RemoveTokenLimit("token_to_remove")

	// Verifica que foi removido
	_, exists := rateLimiter.tokenLimits["token_to_remove"]
	assert.False(t, exists)
}
