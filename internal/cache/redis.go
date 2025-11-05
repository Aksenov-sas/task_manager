package cache

import (
	"blog_platform/internal/config"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func New(cfg *config.Config) (*RedisClient, error) {
	opts, err := redis.ParseURL(fmt.Sprintf("redis://%s", cfg.RedisURL))
	if err != nil {
		return nil, fmt.Errorf("Оишбка чтения Redis URL: %w", err)
	}
	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = client.Ping(ctx).Result()

	if err != nil {
		return nil, fmt.Errorf("Ошибка подключения к Redis: %w", err)
	}
	log.Println("Подключение к Redis: усешно")
	return &RedisClient{client: client}, nil
}

// Set сохраняет значение в Redis
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

// Get получает значения из Redis
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Delete удаляет ключ из Redis
func (r *RedisClient) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// Close закрывает подключение к Redis
func (r *RedisClient) Close() error {
	return r.client.Close()
}
