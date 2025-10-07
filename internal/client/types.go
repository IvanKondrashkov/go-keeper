package client

import (
	"context"
	"fmt"

	cliCfg "github.com/IvanKondrashkov/go-keeper/internal/config/client"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	maxPasswordLen = 6
)

// Client представляет gRPC клиент
type Client struct {
	accessToken  string                     // Токен access
	refreshToken string                     // Токен refresh
	conn         *grpc.ClientConn           // Соединение клиента
	client       pb.GophKeeperServiceClient // Клиент
}

// NewClient создает новый экземпляр gRPC клиента
// Возвращает инициализированный Client или ошибку
func NewClient() (*Client, error) {
	var opts []grpc.DialOption
	if cliCfg.EnableHTTPS {
		creds, err := credentials.NewClientTLSFromFile("cert/server.crt", "")
		if err != nil {
			return nil, fmt.Errorf("failed to load TLS credentials: %w", err)
		}
		opts = append(opts, grpc.WithTransportCredentials(creds))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	_, cancel := context.WithTimeout(context.Background(), cliCfg.TerminationTimeout)
	defer cancel()

	conn, err := grpc.NewClient(cliCfg.ClientAddressGrpc, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return &Client{
		conn:   conn,
		client: pb.NewGophKeeperServiceClient(conn),
	}, nil
}
