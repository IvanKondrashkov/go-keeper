package client

import (
	"context"

	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
)

// Register обертка gRPC клиента
func (c *Client) Register(ctx context.Context, in *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	return c.client.Register(ctx, in)
}

// Login обертка gRPC клиента
func (c *Client) Login(ctx context.Context, in *pb.LoginRequest) (*pb.LoginResponse, error) {
	return c.client.Login(ctx, in)
}

// RefreshToken обертка gRPC клиента
func (c *Client) RefreshToken(ctx context.Context, in *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	return c.client.RefreshToken(ctx, in)
}

// Sync обертка gRPC клиента
func (c *Client) Sync(ctx context.Context, in *pb.SyncRequest) (*pb.SyncResponse, error) {
	return c.client.Sync(ctx, in)
}

// SetAccessToken сеттер для accessToken
func (c *Client) SetAccessToken(accessToken string) {
	c.accessToken = accessToken
}

// SetRefreshToken сеттер для refreshToken
func (c *Client) SetRefreshToken(refreshToken string) {
	c.refreshToken = refreshToken
}

// GetAccessToken геттер для accessToken
func (c *Client) GetAccessToken() string {
	return c.accessToken
}

// GetRefreshToken геттер для refreshToken
func (c *Client) GetRefreshToken() *string {
	return &c.refreshToken
}

// Close закрывает работу с клиентом
func (c *Client) Close() error {
	return c.conn.Close()
}
