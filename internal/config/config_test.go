package config

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load(t *testing.T) {
	// Salva variáveis originais para restaurar depois
	originalEnvs := make(map[string]string)
	envKeys := []string{
		"REDIS_ADDR", "REDIS_PASSWORD", "REDIS_DB",
		"RATE_LIMIT_PER_IP", "RATE_LIMIT_PER_TOKEN",
		"BLOCK_DURATION_SECONDS", "REQUEST_WINDOW_SECONDS",
		"SERVER_PORT", "TOKEN_test123", "TOKEN_special",
	}

	for _, key := range envKeys {
		if val := os.Getenv(key); val != "" {
			originalEnvs[key] = val
		}
		os.Unsetenv(key)
	}

	// Restaura variáveis no final do teste
	defer func() {
		for _, key := range envKeys {
			os.Unsetenv(key)
		}
		for key, val := range originalEnvs {
			os.Setenv(key, val)
		}
	}()

	t.Run("Configuração com valores padrão", func(t *testing.T) {
		config, err := Load()
		require.NoError(t, err)

		assert.Equal(t, "localhost:6379", config.RedisAddr)
		assert.Equal(t, "", config.RedisPassword)
		assert.Equal(t, 0, config.RedisDB)
		assert.Equal(t, 10, config.RateLimitPerIP)
		assert.Equal(t, 100, config.RateLimitPerToken)
		assert.Equal(t, 300, config.BlockDurationSeconds)
		assert.Equal(t, 1, config.RequestWindowSeconds)
		assert.Equal(t, "8080", config.ServerPort)
		assert.Empty(t, config.TokenLimits)
	})

	t.Run("Configuração com variáveis de ambiente", func(t *testing.T) {
		os.Setenv("REDIS_ADDR", "redis:6379")
		os.Setenv("REDIS_PASSWORD", "secret")
		os.Setenv("REDIS_DB", "2")
		os.Setenv("RATE_LIMIT_PER_IP", "20")
		os.Setenv("RATE_LIMIT_PER_TOKEN", "200")
		os.Setenv("BLOCK_DURATION_SECONDS", "600")
		os.Setenv("REQUEST_WINDOW_SECONDS", "2")
		os.Setenv("SERVER_PORT", "9090")
		os.Setenv("TOKEN_test123", "50")
		os.Setenv("TOKEN_special", "500")

		config, err := Load()
		require.NoError(t, err)

		assert.Equal(t, "redis:6379", config.RedisAddr)
		assert.Equal(t, "secret", config.RedisPassword)
		assert.Equal(t, 2, config.RedisDB)
		assert.Equal(t, 20, config.RateLimitPerIP)
		assert.Equal(t, 200, config.RateLimitPerToken)
		assert.Equal(t, 600, config.BlockDurationSeconds)
		assert.Equal(t, 2, config.RequestWindowSeconds)
		assert.Equal(t, "9090", config.ServerPort)

		assert.Len(t, config.TokenLimits, 2)
		assert.Equal(t, 50, config.TokenLimits["test123"])
		assert.Equal(t, 500, config.TokenLimits["special"])
	})

	t.Run("Erro com REDIS_DB inválido", func(t *testing.T) {
		os.Setenv("REDIS_DB", "invalid")

		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "REDIS_DB deve ser um número válido")
	})

	t.Run("Erro com RATE_LIMIT_PER_IP inválido", func(t *testing.T) {
		// Limpa outras variáveis inválidas primeiro
		for _, key := range envKeys {
			os.Unsetenv(key)
		}
		os.Setenv("RATE_LIMIT_PER_IP", "invalid")

		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "RATE_LIMIT_PER_IP deve ser um número válido")
	})
}

func TestConfig_Validate(t *testing.T) {
	t.Run("Configuração válida", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "localhost:6379",
			RateLimitPerIP:       10,
			RateLimitPerToken:    100,
			BlockDurationSeconds: 300,
			RequestWindowSeconds: 1,
		}

		err := config.Validate()
		assert.NoError(t, err)
	})

	t.Run("RATE_LIMIT_PER_IP inválido", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "localhost:6379",
			RateLimitPerIP:       0,
			RateLimitPerToken:    100,
			BlockDurationSeconds: 300,
			RequestWindowSeconds: 1,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "RATE_LIMIT_PER_IP deve ser maior que zero")
	})

	t.Run("RATE_LIMIT_PER_TOKEN inválido", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "localhost:6379",
			RateLimitPerIP:       10,
			RateLimitPerToken:    -1,
			BlockDurationSeconds: 300,
			RequestWindowSeconds: 1,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "RATE_LIMIT_PER_TOKEN deve ser maior que zero")
	})

	t.Run("BLOCK_DURATION_SECONDS inválido", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "localhost:6379",
			RateLimitPerIP:       10,
			RateLimitPerToken:    100,
			BlockDurationSeconds: 0,
			RequestWindowSeconds: 1,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "BLOCK_DURATION_SECONDS deve ser maior que zero")
	})

	t.Run("REQUEST_WINDOW_SECONDS inválido", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "localhost:6379",
			RateLimitPerIP:       10,
			RateLimitPerToken:    100,
			BlockDurationSeconds: 300,
			RequestWindowSeconds: 0,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "REQUEST_WINDOW_SECONDS deve ser maior que zero")
	})

	t.Run("REDIS_ADDR vazio", func(t *testing.T) {
		config := &Config{
			RedisAddr:            "",
			RateLimitPerIP:       10,
			RateLimitPerToken:    100,
			BlockDurationSeconds: 300,
			RequestWindowSeconds: 1,
		}

		err := config.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "REDIS_ADDR não pode estar vazio")
	})
}

func TestConfig_GetDurations(t *testing.T) {
	config := &Config{
		BlockDurationSeconds: 600,
		RequestWindowSeconds: 5,
	}

	t.Run("GetBlockDuration", func(t *testing.T) {
		duration := config.GetBlockDuration()
		assert.Equal(t, 10*time.Minute, duration)
	})

	t.Run("GetRequestWindow", func(t *testing.T) {
		duration := config.GetRequestWindow()
		assert.Equal(t, 5*time.Second, duration)
	})
}

func TestLoadTokenLimits(t *testing.T) {
	// Limpa variáveis de ambiente
	envKeys := []string{"TOKEN_abc", "TOKEN_xyz", "TOKEN_", "NOT_TOKEN_test", "INVALID_TOKEN"}
	for _, key := range envKeys {
		os.Unsetenv(key)
	}

	defer func() {
		for _, key := range envKeys {
			os.Unsetenv(key)
		}
	}()

	t.Run("Carrega tokens válidos", func(t *testing.T) {
		os.Setenv("TOKEN_abc", "100")
		os.Setenv("TOKEN_xyz", "200")
		os.Setenv("NOT_TOKEN_test", "300") // Não deve ser carregado
		os.Setenv("TOKEN_", "400")         // TOKEN vazio, não deve ser carregado

		tokenLimits := loadTokenLimits()

		assert.Len(t, tokenLimits, 2)
		assert.Equal(t, 100, tokenLimits["abc"])
		assert.Equal(t, 200, tokenLimits["xyz"])
		assert.NotContains(t, tokenLimits, "test")
		assert.NotContains(t, tokenLimits, "")
	})

	t.Run("Ignora valores inválidos", func(t *testing.T) {
		// Limpa todas as variáveis TOKEN primeiro
		for _, env := range os.Environ() {
			if strings.HasPrefix(strings.Split(env, "=")[0], "TOKEN_") {
				os.Unsetenv(strings.Split(env, "=")[0])
			}
		}

		os.Setenv("TOKEN_valid", "100")
		os.Setenv("TOKEN_invalid", "not_a_number")

		tokenLimits := loadTokenLimits()

		assert.Len(t, tokenLimits, 1)
		assert.Equal(t, 100, tokenLimits["valid"])
		assert.NotContains(t, tokenLimits, "invalid")
	})
}

func TestGetEnv(t *testing.T) {
	t.Run("Variável existe", func(t *testing.T) {
		os.Setenv("TEST_VAR", "test_value")
		defer os.Unsetenv("TEST_VAR")

		result := getEnv("TEST_VAR", "default")
		assert.Equal(t, "test_value", result)
	})

	t.Run("Variável não existe", func(t *testing.T) {
		os.Unsetenv("NON_EXISTENT_VAR")

		result := getEnv("NON_EXISTENT_VAR", "default")
		assert.Equal(t, "default", result)
	})

	t.Run("Variável vazia", func(t *testing.T) {
		os.Setenv("EMPTY_VAR", "")
		defer os.Unsetenv("EMPTY_VAR")

		result := getEnv("EMPTY_VAR", "default")
		assert.Equal(t, "default", result)
	})
}
