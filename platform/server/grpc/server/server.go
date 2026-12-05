package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/markgredasov/viewcode-platform/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	server *grpc.Server
	config Config
	log    *logger.Logger
}

func New(cfg Config, log *logger.Logger, opts ...grpc.ServerOption) *Server {
	base := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: 5 * time.Minute,
			Time:              2 * time.Minute,
			Timeout:           20 * time.Second,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             30 * time.Second,
			PermitWithoutStream: true,
		}),
	}

	srv := grpc.NewServer(append(base, opts...)...)

	if cfg.EnableReflection {
		reflection.Register(srv)
	}

	return &Server{server: srv, config: cfg, log: log}
}

func (s *Server) Registrar() grpc.ServiceRegistrar {
	return s.server
}

func (s *Server) Run(ctx context.Context) error {
	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.config.Address)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer lis.Close()

	sErr := make(chan error, 1)

	go func() {
		defer func() {
			close(sErr)
		}()

		s.log.WarnContext(ctx, "gRPC server started", logger.String("address", s.config.Address))
		sErr <- s.server.Serve(lis)
	}()

	select {
	case err = <-sErr:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("serve gRPC server: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		s.config.ShutdownTimeout,
	)
	defer cancel()

	s.log.InfoContext(shutdownCtx, "shutting down gRPC server")

	done := make(chan struct{})
	go func() {
		s.server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		s.log.WarnContext(shutdownCtx, "gRPC server stopped")
	case <-shutdownCtx.Done():
		s.server.Stop()
		<-done
		return fmt.Errorf("graceful shutdown timed out, server stopped forcefully")
	}

	return nil
}
