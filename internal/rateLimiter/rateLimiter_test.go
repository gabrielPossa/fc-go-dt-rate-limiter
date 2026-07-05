package ratelimiter_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	storages "github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/Storages"
	ratelimiter "github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/rateLimiter"
)

func newLimiter(t *testing.T, maxIP, maxToken int, window, block time.Duration) (*ratelimiter.RateLimiter, *storages.MemoryStorage) {
	t.Helper()
	t.Setenv("RL_MAX_REQUESTS", strconv.Itoa(maxIP))
	t.Setenv("RL_MAX_REQUESTS_TOKEN", strconv.Itoa(maxToken))
	t.Setenv("RL_REQUEST_WINDOW", window.String())
	t.Setenv("RL_BLOCK_DURATION", block.String())

	storage := storages.NewMemoryStorage()
	return ratelimiter.NewRateLimiter(storage), storage
}

func TestAllowsUpToIPLimit(t *testing.T) {
	rl, _ := newLimiter(t, 3, 100, time.Second, time.Minute)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		allowed, err := rl.Allow(ctx, "1.2.3.4", "")
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i, err)
		}
		if !allowed {
			t.Fatalf("request %d should be allowed (limit is 3)", i)
		}
	}

	allowed, err := rl.Allow(ctx, "1.2.3.4", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request 4 should be denied (limit is 3)")
	}
}

func TestSeparateIPsHaveSeparateCounters(t *testing.T) {
	rl, _ := newLimiter(t, 1, 100, time.Second, time.Minute)
	ctx := context.Background()

	if allowed, _ := rl.Allow(ctx, "1.1.1.1", ""); !allowed {
		t.Fatal("first request from 1.1.1.1 should be allowed")
	}
	if allowed, _ := rl.Allow(ctx, "1.1.1.1", ""); allowed {
		t.Fatal("second request from 1.1.1.1 should be denied")
	}
	if allowed, _ := rl.Allow(ctx, "2.2.2.2", ""); !allowed {
		t.Fatal("request from 2.2.2.2 should not be affected by 1.1.1.1's limit")
	}
}

func TestTokenPrecedenceOverIP(t *testing.T) {
	// Regra de ouro do desafio: limite do token (5) se sobrepõe ao do IP (2).
	rl, _ := newLimiter(t, 2, 5, time.Second, time.Minute)
	ctx := context.Background()

	for i := 1; i <= 5; i++ {
		allowed, err := rl.Allow(ctx, "1.2.3.4", "abc123")
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i, err)
		}
		if !allowed {
			t.Fatalf("request %d with token should be allowed (token limit is 5, IP limit is 2)", i)
		}
	}

	if allowed, _ := rl.Allow(ctx, "1.2.3.4", "abc123"); allowed {
		t.Fatal("request 6 with token should be denied (token limit is 5)")
	}
}

func TestSpecificTokenLimitOverridesDefault(t *testing.T) {
	rl, storage := newLimiter(t, 10, 100, time.Second, time.Minute)
	storage.SetMaxReqToken("token:vip", 2)
	ctx := context.Background()

	if allowed, _ := rl.Allow(ctx, "1.2.3.4", "vip"); !allowed {
		t.Fatal("request 1 should be allowed")
	}
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", "vip"); !allowed {
		t.Fatal("request 2 should be allowed")
	}
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", "vip"); allowed {
		t.Fatal("request 3 should be denied (specific limit for token vip is 2)")
	}
}

func TestBlockOutlastsWindowAndExpires(t *testing.T) {
	rl, _ := newLimiter(t, 1, 100, 30*time.Millisecond, 150*time.Millisecond)
	ctx := context.Background()

	rl.Allow(ctx, "1.2.3.4", "")                             // usa o limite
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", ""); allowed { // excede e bloqueia
		t.Fatal("request over the limit should be denied")
	}

	// A janela de contagem (30ms) expira, mas o bloqueio (150ms) persiste.
	time.Sleep(60 * time.Millisecond)
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", ""); allowed {
		t.Fatal("client should still be blocked after the counting window expires")
	}

	// Após o tempo de bloqueio, volta a ser permitido.
	time.Sleep(150 * time.Millisecond)
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", ""); !allowed {
		t.Fatal("client should be allowed again after the block duration expires")
	}
}

func TestCounterResetsEachWindow(t *testing.T) {
	rl, _ := newLimiter(t, 2, 100, 40*time.Millisecond, time.Minute)
	ctx := context.Background()

	rl.Allow(ctx, "1.2.3.4", "")
	rl.Allow(ctx, "1.2.3.4", "")

	// Espera a janela virar sem exceder o limite: contador deve zerar.
	time.Sleep(60 * time.Millisecond)
	if allowed, _ := rl.Allow(ctx, "1.2.3.4", ""); !allowed {
		t.Fatal("request in a new window should be allowed")
	}
}
