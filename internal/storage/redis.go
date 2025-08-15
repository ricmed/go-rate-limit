package storage

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStorage implementa a interface Storage usando Redis
type RedisStorage struct {
	client *redis.Client
}

// NewRedisStorage cria uma nova instância do RedisStorage
func NewRedisStorage(addr, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Testa a conexão
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("falha ao conectar com Redis: %w", err)
	}

	return &RedisStorage{
		client: client,
	}, nil
}

// Get retorna o valor atual do contador para uma chave específica
func (r *RedisStorage) Get(ctx context.Context, key string) (int, error) {
	countKey := fmt.Sprintf("rate_limit:count:%s", key)

	val, err := r.client.Get(ctx, countKey).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("erro ao buscar contador: %w", err)
	}

	count, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("erro ao converter contador: %w", err)
	}

	return count, nil
}

// Increment incrementa o contador para uma chave específica usando pipeline para atomicidade
func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	countKey := fmt.Sprintf("rate_limit:count:%s", key)

	// Script Lua para garantir atomicidade
	luaScript := `
		local key = KEYS[1]
		local window = tonumber(ARGV[1])
		
		local current = redis.call('GET', key)
		if current == false then
			current = 0
		else
			current = tonumber(current)
		end
		
		local new_count = current + 1
		redis.call('SET', key, new_count)
		redis.call('EXPIRE', key, window)
		
		return new_count
	`

	result, err := r.client.Eval(ctx, luaScript, []string{countKey}, int(window.Seconds())).Result()
	if err != nil {
		return 0, fmt.Errorf("erro ao incrementar contador: %w", err)
	}

	count, ok := result.(int64)
	if !ok {
		return 0, fmt.Errorf("erro ao converter resultado do contador")
	}

	return int(count), nil
}

// IsBlocked verifica se uma chave está bloqueada
func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	blockKey := fmt.Sprintf("rate_limit:block:%s", key)

	exists, err := r.client.Exists(ctx, blockKey).Result()
	if err != nil {
		return false, fmt.Errorf("erro ao verificar bloqueio: %w", err)
	}

	return exists > 0, nil
}

// Block bloqueia uma chave por um período específico
func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	blockKey := fmt.Sprintf("rate_limit:block:%s", key)

	err := r.client.Set(ctx, blockKey, "blocked", duration).Err()
	if err != nil {
		return fmt.Errorf("erro ao bloquear chave: %w", err)
	}

	return nil
}

// Reset reseta o contador de uma chave específica
func (r *RedisStorage) Reset(ctx context.Context, key string) error {
	countKey := fmt.Sprintf("rate_limit:count:%s", key)

	err := r.client.Del(ctx, countKey).Err()
	if err != nil {
		return fmt.Errorf("erro ao resetar contador: %w", err)
	}

	return nil
}

// Close fecha a conexão com o Redis
func (r *RedisStorage) Close() error {
	return r.client.Close()
}
