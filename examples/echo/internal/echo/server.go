package echo

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Listen string
}

type Server struct {
	listener net.Listener
	http     *http.Server
}

func (c Config) NewServer(ctx context.Context) (*Server, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp4", c.Listen)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", c.Listen, err)
	}
	return &Server{ln, &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second}}, nil
}

// Run owns the listener and waits for both Serve and graceful shutdown.
func (s *Server) Run(ctx context.Context) error {
	done := make(chan error, 1)
	go func() { done <- s.http.Serve(s.listener) }()
	fmt.Println("LISTEN", s.listener.Addr())

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}

	drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := s.http.Shutdown(drain)
	if err != nil {
		_ = s.http.Close()
	}
	if serveErr := <-done; !errors.Is(serveErr, http.ErrServerClosed) {
		return errors.Join(err, serveErr)
	}
	return err
}
