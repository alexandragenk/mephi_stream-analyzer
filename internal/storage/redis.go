package storage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
		ttl:    10 * time.Minute,
	}
}

func (s *RedisStore) SaveLast(ctx context.Context, ev model.Ingest) error {
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}

	if err := s.client.Set(ctx, "last:global", data, s.ttl).Err(); err != nil {
		return err
	}

	key := "last:" + ev.Device
	if err := s.client.Set(ctx, key, data, s.ttl).Err(); err != nil {
		return err
	}

	return nil
}

func (s *RedisStore) SaveStats(ctx context.Context, st model.Stats) error {
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, "stats:global", data, s.ttl).Err()
}

func (s *RedisStore) GetStats(ctx context.Context) (model.Stats, bool, error) {
	val, err := s.client.Get(ctx, "stats:global").Result()
	if err == redis.Nil {
		return model.Stats{}, false, nil
	}
	if err != nil {
		return model.Stats{}, false, err
	}

	var st model.Stats
	if err := json.Unmarshal([]byte(val), &st); err != nil {
		return model.Stats{}, false, err
	}
	return st, true, nil
}
