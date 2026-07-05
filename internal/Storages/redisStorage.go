package storages

import (
	"context"
	"strconv"
	"time"

	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	redisClient *redis.Client
	logger      utils.LOGGER
}

func NewRedisStorage(redisClient *redis.Client) *RedisStorage {
	return &RedisStorage{
		redisClient: redisClient,
		logger:      utils.GetLogger(),
	}
}

func (rs *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	redisKey := generateRedisKey(key, incrementKT)
	pipe := rs.redisClient.TxPipeline()
	incr := pipe.Incr(ctx, redisKey)
	pipe.ExpireNX(ctx, redisKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return -1, err
	}

	return int(incr.Val()), nil
}

func (rs *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return rs.redisClient.Set(ctx, generateRedisKey(key, blockedKT), 1, duration).Err()
}

func (rs *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	n, err := rs.redisClient.Exists(ctx, generateRedisKey(key, blockedKT)).Result()
	return n > 0, err
}

func (rs *RedisStorage) GetMaxReqToken(ctx context.Context, key string, defaultValue int) int {
	redisKey := generateRedisKey(key, maxReqTokenKT)
	r, err := rs.redisClient.Get(ctx, redisKey).Result()
	if err != nil {
		// redis.Nil = sem limite especial configurado; qualquer outro erro
		// não pode passar em silêncio (Redis fora do ar viraria default mudo).
		if err != redis.Nil {
			rs.logger.Errorf("failed to get max req for %s: %v", redisKey, err)
		}
		return defaultValue
	}
	v, err := strconv.Atoi(r)
	if err != nil {
		rs.logger.Errorf("invalid max req value for %s: %q", redisKey, r)
		return defaultValue
	}
	return v
}

type keyType int

const (
	incrementKT keyType = iota
	blockedKT
	maxReqTokenKT
)

func generateRedisKey(key string, kt keyType) string {
	baseKey := "rate_limiter:"
	switch kt {
	case incrementKT:
		return baseKey + "rtl:" + key
	case blockedKT:
		return baseKey + "blocked:" + key
	case maxReqTokenKT:
		return baseKey + "maxreq" + key
	}
	panic("unknown key type")
}
