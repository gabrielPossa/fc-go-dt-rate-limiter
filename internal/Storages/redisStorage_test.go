package storages_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	storages "github.com/gabrielPossa/fc-go-dt-rate-limiter/internal/Storages"
	"github.com/redis/go-redis/v9"
)

func newRedisStorage(t *testing.T) (*storages.RedisStorage, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return storages.NewRedisStorage(client), mr
}

func TestIncrementCountsWithinWindow(t *testing.T) {
	rs, _ := newRedisStorage(t)
	ctx := context.Background()

	for want := 1; want <= 3; want++ {
		got, err := rs.Increment(ctx, "ip:1.2.3.4", time.Second)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("expected count %d, got %d", want, got)
		}
	}
}

func TestIncrementResetsAfterWindow(t *testing.T) {
	rs, mr := newRedisStorage(t)
	ctx := context.Background()

	if _, err := rs.Increment(ctx, "ip:1.2.3.4", time.Second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := rs.Increment(ctx, "ip:1.2.3.4", time.Second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Avança o relógio do miniredis além da janela: a chave expira.
	mr.FastForward(2 * time.Second)

	got, err := rs.Increment(ctx, "ip:1.2.3.4", time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 1 {
		t.Fatalf("expected counter to reset to 1 after window, got %d", got)
	}
}

func TestBlockAndUnblockByTTL(t *testing.T) {
	rs, mr := newRedisStorage(t)
	ctx := context.Background()

	if err := rs.Block(ctx, "ip:1.2.3.4", time.Minute); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	blocked, err := rs.IsBlocked(ctx, "ip:1.2.3.4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !blocked {
		t.Fatal("key should be blocked")
	}

	mr.FastForward(2 * time.Minute)

	blocked, err = rs.IsBlocked(ctx, "ip:1.2.3.4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if blocked {
		t.Fatal("block should expire via TTL")
	}
}

func TestGetMaxReqTokenReadsConfiguredLimit(t *testing.T) {
	rs, mr := newRedisStorage(t)
	ctx := context.Background()

	// Contrato da chave: o limiter passa "token:<TOKEN>" e o storage monta
	// "rate_limiter:maxreqtoken:<TOKEN>" — é assim que o operador cadastra.
	if err := mr.Set("rate_limiter:maxreqtoken:abc123", "7"); err != nil {
		t.Fatalf("seeding miniredis: %v", err)
	}

	if got := rs.GetMaxReqToken(ctx, "token:abc123", 100); got != 7 {
		t.Fatalf("expected configured limit 7, got %d", got)
	}
}

func TestGetMaxReqTokenFallsBackToDefault(t *testing.T) {
	rs, _ := newRedisStorage(t)
	ctx := context.Background()

	if got := rs.GetMaxReqToken(ctx, "token:unknown", 42); got != 42 {
		t.Fatalf("expected default 42 for unconfigured token, got %d", got)
	}
}
