package client

import (
	"go.uber.org/zap"

	"github.com/spf13/cobra"
)

// Глобальные переменные клиента со значениями по умолчанию
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
	BuiltBy = "unknown"
)

// NewVersionCommand создает рутовую команду получения информации о сборке клиента
func NewVersionCommand(cli *Client) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show client version information",
		Run: func(cmd *cobra.Command, args []string) {
			cli.Logger.Log.Info("Client version information",
				zap.String("version", Version),
				zap.String("commit", Commit),
				zap.String("build_date", Date),
				zap.String("built_by", BuiltBy))
		},
	}
}
