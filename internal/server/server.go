package server

import (
	"cachepilot"
	"cachepilot/internal/engine"
	"cachepilot/internal/httpapi"
	"cachepilot/internal/webui"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

const DefaultAddr = "127.0.0.1:8091"

type Server struct {
	engine  *engine.Engine
	handler http.Handler
}

func New(e *engine.Engine) (*Server, error) {
	api, err := httpapi.New(e)
	if err != nil {
		return nil, err
	}
	ui, err := webui.New(cachepilot.WebFS, cachepilot.WebRoot)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api.Handler())
	mux.Handle("/", ui)
	return &Server{engine: e, handler: security(mux)}, nil
}
func (s *Server) Engine() *engine.Engine { return s.engine }
func (s *Server) Handler() http.Handler  { return s.handler }
func (s *Server) Serve(ctx context.Context, addr string) error {
	if addr == "" {
		addr = DefaultAddr
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: s.handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return fmt.Errorf("server: shutdown: %w", err)
		}
		err := <-done
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
