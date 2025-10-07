package client

import (
	"context"
	"fmt"

	"github.com/IvanKondrashkov/go-keeper/internal/config/client"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"github.com/spf13/cobra"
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
			fmt.Println("Error: Password must be at least 6 characters long")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), client.TerminationTimeout)
		defer cancel()

		resp, err := cli.Register(ctx, &pb.RegisterRequest{
			Login:    &login,
			Password: &password,
		})
		if err != nil {
			fmt.Printf("Registration failed: %v\n", err)
			return
		}

		fmt.Printf("Successfully registered user: %s\n", login)
		fmt.Printf("User ID: %s\n", *resp.UserId)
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
			fmt.Printf("Login failed: %v\n", err)
			return
		}
		cli.SetAccessToken(resp.GetAccessToken())
		cli.SetRefreshToken(resp.GetRefreshToken())

		fmt.Printf("Successfully logged in as: %s\n", login)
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
			fmt.Printf("Refresh failed: %v\n", err)
			return
		}
		cli.SetAccessToken(resp.GetAccessToken())
		cli.SetRefreshToken(resp.GetRefreshToken())

		fmt.Printf("Successfully refreshed tokens\n")
	}
}
