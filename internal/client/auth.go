package client

import (
	"context"

	"github.com/IvanKondrashkov/go-keeper/internal/config/client"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

// NewAuthCommand создает рутовую команду регистрации, аутентификации и авторизации пользователя
func NewAuthCommand(cli *Client) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "auth",
		Short: "Authentication commands",
	}

	rootCmd.AddCommand(NewRegisterCommand(cli))
	rootCmd.AddCommand(NewLoginCommand(cli))
	rootCmd.AddCommand(NewRefreshCommand(cli))
	return rootCmd
}

// NewRegisterCommand создает команду регистрации пользователя
func NewRegisterCommand(cli *Client) *cobra.Command {
	registerCmd := &cobra.Command{
		Use:   "register [login] [password]",
		Short: "Register a new user",
		Args:  cobra.ExactArgs(2),
		Run:   registerHandler(cli),
	}

	registerCmd.Flags().StringP("login", "l", "", "Username for login")
	registerCmd.Flags().StringP("password", "p", "", "Password for login")
	return registerCmd
}

// NewLoginCommand создает команду аутентификации и авторизации пользователя
func NewLoginCommand(cli *Client) *cobra.Command {
	loginCmd := &cobra.Command{
		Use:   "login [login] [password]",
		Short: "Login user",
		Args:  cobra.ExactArgs(2),
		Run:   loginHandler(cli),
	}

	loginCmd.Flags().StringP("login", "l", "", "Username for login")
	loginCmd.Flags().StringP("password", "p", "", "Password for login")
	return loginCmd
}

// NewRefreshCommand создает команду перевыпуска токена пользователя
func NewRefreshCommand(cli *Client) *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "Refresh access token user",
		Args:  cobra.NoArgs,
		Run:   refreshHandler(cli),
	}
}

// registerHandler регистрация пользователя в системе
func registerHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		login := args[0]
		password := args[1]

		if len(password) < maxPasswordLen {
			cli.Logger.Log.Error("Password must be at least 6 characters long")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		resp, err := cli.Register(ctx, &pb.RegisterRequest{
			Login:    &login,
			Password: &password,
		})
		if err != nil {
			cli.Logger.Log.Error("Registration failed:", zap.Error(err))
			return
		}

		cli.Logger.Log.Info("Successfully registered user:", zap.String("login", login))
		cli.Logger.Log.Info("User ID:", zap.String("userID", *resp.UserId))
	}
}

// loginHandler аутентификация и авторизация пользователя в системе
func loginHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		login := args[0]
		password := args[1]

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		resp, err := cli.Login(ctx, &pb.LoginRequest{
			Login:    &login,
			Password: &password,
		})
		if err != nil {
			cli.Logger.Log.Error("Login failed:", zap.Error(err))
			return
		}
		cli.SetAccessToken(resp.GetAccessToken())
		cli.SetRefreshToken(resp.GetRefreshToken())

		cli.Logger.Log.Info("Successfully logged in as:", zap.String("login", login))
	}
}

// refreshHandler перевыпуск токенов пользователя в системе
func refreshHandler(cli *Client) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		md := metadata.New(map[string]string{
			"authorization": "Bearer " + cli.GetAccessToken(),
		})

		ctx = metadata.NewOutgoingContext(ctx, md)
		resp, err := cli.RefreshToken(ctx, &pb.RefreshTokenRequest{
			RefreshToken: cli.GetRefreshToken(),
		})
		if err != nil {
			cli.Logger.Log.Error("Refresh failed:", zap.Error(err))
			return
		}
		cli.SetAccessToken(resp.GetAccessToken())
		cli.SetRefreshToken(resp.GetRefreshToken())

		cli.Logger.Log.Info("Successfully refreshed tokens")
	}
}
