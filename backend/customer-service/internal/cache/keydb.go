package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// KeyDBClient wraps a Redis-compatible client connected to KeyDB.
type KeyDBClient struct {
	client *redis.Client
}

func NewKeyDBClient(addr string) *KeyDBClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})
	return &KeyDBClient{client: rdb}
}

func (k *KeyDBClient) Ping(ctx context.Context) error {
	return k.client.Ping(ctx).Err()
}

func (k *KeyDBClient) SetJSON(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return k.client.Set(ctx, key, data, ttl).Err()
}

func (k *KeyDBClient) GetJSON(ctx context.Context, key string, dest interface{}) (bool, error) {
	raw, err := k.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return false, err
	}
	return true, nil
}

func (k *KeyDBClient) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return k.client.Del(ctx, keys...).Err()
}

func (k *KeyDBClient) Close() error {
	return k.client.Close()
}
