package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Alamezon/playlist-service/internal/app"
	"github.com/Alamezon/playlist-service/internal/config"
	pg "github.com/Alamezon/playlist-service/internal/storage/postgres"

	playlistv1 "github.com/Alamezon/playlist-service/gen/playlist/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	addr := ":" + cfg.GRPCPort

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbPool, err := pg.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db init error: %v", err)
	}
	defer dbPool.Close()

	// App wires: repo + services + clients + interceptors
	a, err := app.New(dbPool, cfg)
	if err != nil {
		log.Fatalf("app init error: %v", err)
	}
	defer func() { _ = a.Close() }()

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(a.UnaryInterceptor),
	)

	playlistv1.RegisterPlaylistServiceServer(s, a.PlaylistServer)

	// Health
	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(s, hs)

	// Reflection
	reflection.Register(s)

	// Serve
	go func() {
		log.Printf("playlist-service listening on %s", addr)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("grpc serve error: %v", err)
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Printf("shutting down...")
	s.GracefulStop()
}
