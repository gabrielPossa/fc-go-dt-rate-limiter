package middlewares_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	middlewares "github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/Middlewares"
	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
)

type stubLimiter struct {
	allowed  bool
	err      error
	gotIP    string
	gotToken string
}

func (s *stubLimiter) Allow(ctx context.Context, ip, token string) (bool, error) {
	s.gotIP = ip
	s.gotToken = token
	return s.allowed, s.err
}

func doRequest(t *testing.T, limiter *stubLimiter, header http.Header) *http.Response {
	t.Helper()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	handler := middlewares.RateLimiter(limiter, utils.GetLogger())(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Result()
}

func TestAllowedRequestPassesThrough(t *testing.T) {
	resp := doRequest(t, &stubLimiter{allowed: true}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestDeniedRequestReturns429WithExactBody(t *testing.T) {
	resp := doRequest(t, &stubLimiter{allowed: false}, nil)

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}
	// Comparação byte a byte: o desafio exige exatamente esta mensagem.
	if string(body) != middlewares.LimitExceededMessage {
		t.Fatalf("body mismatch:\nwant %q\ngot  %q", middlewares.LimitExceededMessage, string(body))
	}
}

func TestLimiterErrorReturns500(t *testing.T) {
	resp := doRequest(t, &stubLimiter{err: errors.New("redis down")}, nil)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestTokenIsReadFromAPIKeyHeader(t *testing.T) {
	limiter := &stubLimiter{allowed: true}
	doRequest(t, limiter, http.Header{"API_KEY": []string{"abc123"}})

	if limiter.gotToken != "abc123" {
		t.Fatalf("expected token %q to reach the limiter, got %q", "abc123", limiter.gotToken)
	}
}

func TestClientIPReachesLimiter(t *testing.T) {
	limiter := &stubLimiter{allowed: true}
	doRequest(t, limiter, nil)

	// httptest.NewRequest usa RemoteAddr 192.0.2.1:1234.
	if limiter.gotIP != "192.0.2.1" {
		t.Fatalf("expected IP 192.0.2.1 to reach the limiter, got %q", limiter.gotIP)
	}
}

func TestForgedXFFIsIgnoredByDefault(t *testing.T) {
	limiter := &stubLimiter{allowed: true}
	doRequest(t, limiter, http.Header{"X-Forwarded-For": []string{"66.51.23.7"}})

	// Sem TRUST_PROXY_HEADERS=true, o header forjável não pode virar chave.
	if limiter.gotIP != "192.0.2.1" {
		t.Fatalf("forged X-Forwarded-For must be ignored; limiter saw %q", limiter.gotIP)
	}
}
