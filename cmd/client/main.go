package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/IvanKondrashkov/go-keeper/internal/client"
	cliCfg "github.com/IvanKondrashkov/go-keeper/internal/config/client"
	"github.com/IvanKondrashkov/go-keeper/internal/logger"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// Go Keeper Client
// Консольный клиент
func main() {
	err := cliCfg.ParseConfig()
	if err != nil {
		log.Fatal(err)
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	zl, err := logger.NewZapLogger(cliCfg.LogLevel)
	if err != nil {
		return err
	}
	defer zl.Sync()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer cancel()

	newClient, err := client.NewClient(zl)
	if err != nil {
		return err
	}
	defer func() {
		if err := newClient.Close(); err != nil {
			zl.Log.Error("Error closing client", zap.Error(err))
		}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return runClient(ctx, zl, newClient)
	}
}

func runClient(ctx context.Context, zl *logger.ZapLogger, cli *client.Client) error {
	errChan := make(chan error, 1)

	rootCmd := &cobra.Command{
		Use:   "keeper",
		Short: "GoKeeper - Secure password and data storage client",
		Long:  "A secure client for storing and synchronizing passwords, cards, files, and other sensitive data",
	}

	rootCmd.AddCommand(client.NewAuthCommand(cli))
	rootCmd.AddCommand(client.NewSyncCommand(cli))
	rootCmd.AddCommand(client.NewVersionCommand(cli))
	rootCmd.AddCommand(client.NewStoreCommand(cli))

	go func() {
		zl.Log.Info("gRPC client starting", zap.String("address", cliCfg.ClientAddressGrpc), zap.Bool("tls", cliCfg.EnableHTTPS))
		errChan <- rootCmd.Execute()
	}()

	select {
	case <-ctx.Done():
		zl.Log.Info("Received signal, shutting down gracefully", zap.String("signal", "context canceled"))
		zl.Log.Info("Stopping gRPC client...")
		zl.Log.Info("Client stopped gracefully")
		return nil

	case err := <-errChan:
		if err != nil {
			zl.Log.Error("Client error", zap.Error(err))
			return err
		}
		return nil
	}
}
