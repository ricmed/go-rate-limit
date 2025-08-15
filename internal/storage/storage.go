package storage

import (
	"context"
	"time"
)

// Storage representa a interface para diferentes estratégias de persistência
type Storage interface {
	// Get retorna o valor atual do contador para uma chave específica
	Get(ctx context.Context, key string) (int, error)

	// Increment incrementa o contador para uma chave específica
	// Se a chave não existir, ela será criada com valor 1
	// Retorna o novo valor após o incremento
	Increment(ctx context.Context, key string, window time.Duration) (int, error)

	// IsBlocked verifica se uma chave está bloqueada
	IsBlocked(ctx context.Context, key string) (bool, error)

	// Block bloqueia uma chave por um período específico
	Block(ctx context.Context, key string, duration time.Duration) error

	// Reset reseta o contador de uma chave específica
	Reset(ctx context.Context, key string) error

	// Close fecha a conexão com o storage
	Close() error
}
