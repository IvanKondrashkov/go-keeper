package client

import (
	"context"

	"github.com/IvanKondrashkov/go-keeper/internal/config/client"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

// NewSyncCommand создает рутовую команду синхронизации данных пользователя
func NewSyncCommand(cli *Client) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "sync",
		Short: "Data synchronization commands",
	}

	rootCmd.AddCommand(NewAllCommand(cli))
	return rootCmd
}

// NewAllCommand создает команду синхронизации всех данных пользователя
func NewAllCommand(cli *Client) *cobra.Command {
	return &cobra.Command{
		Use:   "all",
		Short: "Synchronize all user data",
		Args:  cobra.NoArgs,
		Run:   syncHandler(cli),
	}
}

// syncHandler синхронизация данных пользователя в системе
func syncHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		ctx = metadata.NewOutgoingContext(ctx, md)
		resp, err := cli.Sync(ctx, &pb.SyncRequest{})
		if err != nil {
			cli.Logger.Log.Error("Synchronization failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Synchronization completed successfully")
		cli.Logger.Log.Info("Records synchronized:", zap.Any("records", resp.GetRecords()))
	}
}
