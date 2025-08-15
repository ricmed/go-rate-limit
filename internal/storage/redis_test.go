package storage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisStorage_Integration(t *testing.T) {
	// Este teste requer Redis rodando
	// Pule se não estiver disponível
	storage, err := NewRedisStorage("localhost:6379", "", 1) // Use DB 1 para testes
	if err != nil {
		t.Skip("Redis não disponível para testes de integração")
	}
	defer storage.Close()

	ctx := context.Background()
	testKey := "test_key_" + time.Now().Format("20060102150405")

	t.Run("Get valor inexistente retorna 0", func(t *testing.T) {
		count, err := storage.Get(ctx, testKey)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Increment cria e incrementa contador", func(t *testing.T) {
		count, err := storage.Increment(ctx, testKey, time.Second)
		require.NoError(t, err)
		assert.Equal(t, 1, count)

		// Segundo increment
		count, err = storage.Increment(ctx, testKey, time.Second)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})

	t.Run("Get retorna valor atual", func(t *testing.T) {
		count, err := storage.Get(ctx, testKey)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})

	t.Run("IsBlocked retorna false quando não bloqueado", func(t *testing.T) {
		blocked, err := storage.IsBlocked(ctx, testKey)
		require.NoError(t, err)
		assert.False(t, blocked)
	})

	t.Run("Block bloqueia chave", func(t *testing.T) {
		err := storage.Block(ctx, testKey, time.Second)
		require.NoError(t, err)

		blocked, err := storage.IsBlocked(ctx, testKey)
		require.NoError(t, err)
		assert.True(t, blocked)
	})

	t.Run("Reset remove contador", func(t *testing.T) {
		err := storage.Reset(ctx, testKey)
		require.NoError(t, err)

		count, err := storage.Get(ctx, testKey)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Bloqueio expira", func(t *testing.T) {
		shortTestKey := testKey + "_short"

		// Bloqueia por tempo muito curto
		err := storage.Block(ctx, shortTestKey, 100*time.Millisecond)
		require.NoError(t, err)

		blocked, err := storage.IsBlocked(ctx, shortTestKey)
		require.NoError(t, err)
		assert.True(t, blocked)

		// Aguarda expirar
		time.Sleep(200 * time.Millisecond)

		blocked, err = storage.IsBlocked(ctx, shortTestKey)
		require.NoError(t, err)
		assert.False(t, blocked)
	})
}

func TestRedisStorage_NewRedisStorage(t *testing.T) {
	t.Run("Conexão inválida retorna erro", func(t *testing.T) {
		_, err := NewRedisStorage("invalid:99999", "", 0)
		assert.Error(t, err)
	})
}
