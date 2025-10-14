package client

import (
	"context"
	"fmt"

	cliCfg "github.com/IvanKondrashkov/go-keeper/internal/config/client"
	"github.com/IvanKondrashkov/go-keeper/internal/logger"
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
	Logger       *logger.ZapLogger          // Логгер для записи событий
	conn         *grpc.ClientConn           // Соединение клиента
	client       pb.GophKeeperServiceClient // Клиент
}

// NewClient создает новый экземпляр gRPC клиента
// Возвращает инициализированный Client или ошибку
func NewClient(zl *logger.ZapLogger) (*Client, error) {
	var opts []grpc.DialOption
	if cliCfg.EnableHTTPS {
		creds, err := credentials.NewClientTLSFromFile(cliCfg.PathCert, "")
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
		Logger: zl,
		conn:   conn,
		client: pb.NewGophKeeperServiceClient(conn),
	}, nil
}
