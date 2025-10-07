package client

import (
	"fmt"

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
func NewVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show client version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Print(String())
		},
	}
}

func String() string {
	return fmt.Sprintf("Version: %s\nCommit: %s\nBuild Date: %s\nBuilt By: %s", Version, Commit, Date, BuiltBy)
}
