package ratelimiter

import (
	"context"
	"time"

	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
)

type RateLimiterStorage interface {
	Increment(ctx context.Context, key string, window time.Duration) (int, error)
	Block(ctx context.Context, key string, duration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
	GetMaxReqToken(ctx context.Context, key string, defaulValue int) int
}

type RateLimiter struct {
	storage            RateLimiterStorage
	maxReq             int
	maxReqTokenDefault int
	reqWindow          time.Duration
	blockDuration      time.Duration
	logger             utils.LOGGER
}

func (rl RateLimiter) Allow(ctx context.Context, ip, token string) (bool, error) {
	var key string
	isToken := false
	if token != "" {
		key = "token:" + token
		isToken = true
	} else {
		key = "ip:" + ip
	}

	bloked, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}

	if bloked {
		return false, nil
	}

	count, err := rl.storage.Increment(ctx, key, rl.reqWindow)
	if err != nil {
		return false, err
	}

	var maxReq int
	if isToken {
		maxReq = rl.storage.GetMaxReqToken(ctx, key, rl.maxReqTokenDefault)
	} else {
		maxReq = rl.maxReq
	}

	if count > maxReq {
		err := rl.storage.Block(ctx, key, rl.blockDuration)
		if err != nil {
			rl.logger.Errorf("failed to block key %s: %v", key, err)
		}
		return false, nil
	}

	return true, nil
}

func NewRateLimiter(storage RateLimiterStorage) *RateLimiter {
	return &RateLimiter{
		storage:            storage,
		maxReq:             utils.GetIntEnv("RL_MAX_REQUESTS", 10),
		maxReqTokenDefault: utils.GetIntEnv("RL_MAX_REQUESTS_TOKEN", 100),
		reqWindow:          utils.GetDurationEnv("RL_REQUEST_WINDOW", time.Second),
		blockDuration:      utils.GetDurationEnv("RL_BLOCK_DURATION", 30*time.Second),
		logger:             utils.GetLogger(),
	}
}
