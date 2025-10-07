package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	serverCfg "github.com/IvanKondrashkov/go-keeper/internal/config/server"
	"github.com/IvanKondrashkov/go-keeper/internal/logger"
	"github.com/IvanKondrashkov/go-keeper/internal/service/grpc"
	"github.com/IvanKondrashkov/go-keeper/internal/storage/db"
	"github.com/IvanKondrashkov/go-keeper/internal/storage/s3"

	"go.uber.org/zap"
)

// Go Keeper Server
// API сервиса менеджера паролей
func main() {
	err := serverCfg.ParseConfig()
	if err != nil {
		log.Fatal(err)
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	zl, err := logger.NewZapLogger(serverCfg.LogLevel)
	if err != nil {
		return err
	}
	defer zl.Sync()

	ctx, cancel := context.WithTimeout(context.Background(), serverCfg.TerminationTimeout)
	defer cancel()

	var newRepository grpc.Repository
	var newS3Repository grpc.S3Repository

	if serverCfg.DatabaseDSN != "" {
		newRepository, err = db.NewRepository(ctx, zl, serverCfg.DatabaseDSN)
		if err != nil {
			return err
		}
		defer newRepository.Close()
	}

	if serverCfg.AwsID != "" && serverCfg.AwsKey != "" {
		newS3Repository, err = s3.NewS3Repository()
		if err != nil {
			return err
		}
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		newGrpcServer := grpc.NewServer(zl, newRepository, newS3Repository)

		return runServer(zl, newGrpcServer)
	}
}

func runServer(zl *logger.ZapLogger, grpcServer *grpc.Server) error {
	sigChan := make(chan os.Signal, 1)
	errChan := make(chan error, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)

	go func() {
		zl.Log.Info("gRPC server starting", zap.String("address", serverCfg.ServerAddressGrpc), zap.Bool("tls", serverCfg.EnableHTTPS))
		errChan <- grpcServer.Start()
	}()

	select {
	case sig := <-sigChan:
		_, cancel := context.WithTimeout(context.Background(), serverCfg.TerminationTimeout)
		defer cancel()

		zl.Log.Info("Received signal, shutting down gracefully", zap.String("signal", sig.String()))
		zl.Log.Info("Stopping gRPC server...")
		grpcServer.Stop()

		zl.Log.Info("Server stopped gracefully")
		return nil

	case err := <-errChan:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			zl.Log.Error("Server error", zap.Error(err))
			return err
		}
		return nil
	}
}
