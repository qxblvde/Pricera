package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"time"

	pb "github.com/qxblvde/Pricera/api/pricesv1"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/adapters/grpcapi"
	"github.com/qxblvde/Pricera/internal/adapters/httpapi"
	"github.com/qxblvde/Pricera/internal/application"
	"google.golang.org/grpc"
)

type servers struct {
	http *http.Server
	rpc  *grpc.Server
}

func newServers(addr string, pricing *application.Service, authenticator *auth.Auth) servers {
	rpc := grpc.NewServer()
	pb.RegisterPricesServer(rpc, &grpcapi.Prices{Reader: pricing, Auth: authenticator})
	return servers{
		http: &http.Server{Addr: addr, Handler: httpapi.NewServer(pricing, authenticator), ReadHeaderTimeout: 5 * time.Second},
		rpc:  rpc,
	}
}

func (s servers) serve(ctx context.Context, stop context.CancelFunc, logger *slog.Logger, listener net.Listener) {
	go func() {
		if err := s.rpc.Serve(listener); err != nil {
			logger.Error("grpc", "error", err)
			stop()
		}
	}()

	if os.Getenv("PPROF") == "1" {
		debug := startProfiler(logger)
		defer debug.Close()
	}

	go func() {
		logger.Info("pricera started", "addr", s.http.Addr)
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stopRPC := context.AfterFunc(shutdownCtx, s.rpc.Stop)
	defer stopRPC()
	_ = s.http.Shutdown(shutdownCtx)
	s.rpc.GracefulStop()
}

func startProfiler(logger *slog.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	debug := &http.Server{Addr: "127.0.0.1:6060", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		if err := debug.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Warn("pprof", "error", err)
		}
	}()

	return debug
}
