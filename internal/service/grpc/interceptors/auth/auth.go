package auth

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Authentication обрабатывает аутентификацию для gRPC
func Authentication(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	md, ok := metadata.FromIncomingContext(ctx)

	if info.FullMethod == "/keeper.GophKeeperService/Register" || info.FullMethod == "/keeper.GophKeeperService/Login" {
		return handler(ctx, req)
	}

	authHeaders := md.Get(authHeader)
	if !ok || len(authHeaders) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "Auth header is empty!")
	}

	token := strings.Split(authHeaders[0], " ")[1]
	userID, err := ValidateToken(token)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Token is invalidate!")
	}

	ctx = SetContextUserID(ctx, *userID)
	return handler(ctx, req)
}

// SendHeader отправляет заголовок на сервер gRPC
func SendHeader(ctx context.Context, token string) error {
	md := metadata.Pairs(
		authHeader, "Bearer "+token,
	)

	err := grpc.SendHeader(ctx, md)
	if err != nil {
		return status.Errorf(codes.Internal, "Send header authorization  error!")
	}
	return err
}
