package webserver

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type method string

const (
	POST method = "POST"
	GET  method = "GET"
)

type WebServer struct {
	Router        chi.Router
	WebServerPort string
}

func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		WebServerPort: ":" + serverPort,
	}
}

func (s *WebServer) AddHandler(path string, m method, handler http.HandlerFunc) {
	s.Router.Method(string(m), path, handler)
}

func (s *WebServer) AddMiddlewares(middlewares ...func(http.Handler) http.Handler) {
	s.Router.Use(middlewares...)
}

// Start blocks serving HTTP until ctx is cancelled, then drains in-flight
// requests before returning.
func (s *WebServer) Start(ctx context.Context) error {
	srv := &http.Server{Addr: s.WebServerPort, Handler: s.Router}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
