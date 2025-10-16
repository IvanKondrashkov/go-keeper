package grpc_test

import (
	"context"
	"testing"

	serverCfg "github.com/IvanKondrashkov/go-keeper/internal/config/server"
	"github.com/IvanKondrashkov/go-keeper/internal/crypto"
	"github.com/IvanKondrashkov/go-keeper/internal/logger"
	"github.com/IvanKondrashkov/go-keeper/internal/mock"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
	"github.com/IvanKondrashkov/go-keeper/internal/service/grpc"
	customError "github.com/IvanKondrashkov/go-keeper/internal/storage"
	"github.com/IvanKondrashkov/go-keeper/internal/storage/db"
	"github.com/IvanKondrashkov/go-keeper/internal/storage/s3"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func setUpServer() *grpc.Server {
	zl, _ := logger.NewZapLogger(serverCfg.LogLevel)
	newRepository, _ := db.NewRepository(context.Background(), zl, serverCfg.DatabaseDSN)
	newS3Repository, _ := s3.NewS3Repository()

	return &grpc.Server{
		Logger:        zl,
		Repository:    newRepository,
		S3Repository:  newS3Repository,
		CryptoManager: crypto.NewCrypto(),
	}
}

func TestRegister(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name     string
		login    string
		password string
		status   codes.Code
	}{
		{
			name:     "ok",
			login:    "Djon",
			password: "123456",
			status:   codes.OK,
		},
		{
			name:     "user already exists",
			login:    "Djon",
			password: "123456",
			status:   codes.AlreadyExists,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &pb.RegisterRequest{
				Login:    &tt.login,
				Password: &tt.password,
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			if tt.status == codes.OK {
				userID := uuid.New()
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().BeginTx(gomock.Any()).Return(nil, nil)
				pgMock.EXPECT().Register(gomock.Any(), nil, tt.login, tt.password).Return(&userID, nil)
				pgMock.EXPECT().Commit(gomock.Any(), nil).Return(nil)

				server.Repository = pgMock
				resp, err := server.Register(context.Background(), req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.GetUserId())
			}

			if tt.status == codes.AlreadyExists {
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().BeginTx(gomock.Any()).Return(nil, nil)
				pgMock.EXPECT().Register(gomock.Any(), nil, tt.login, tt.password).Return(nil, customError.ErrLoginAlreadyExists)
				pgMock.EXPECT().Rollback(gomock.Any(), nil).Return(nil)

				server.Repository = pgMock
				resp, err := server.Register(context.Background(), req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.Nil(t, resp)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	server := setUpServer()
	tests := []struct {
		name     string
		login    string
		password string
		status   codes.Code
	}{
		{
			name:     "ok",
			login:    "Djon",
			password: "123456",
			status:   codes.OK,
		},
		{
			name:     "user unauthenticated",
			login:    "Djon",
			password: "123456",
			status:   codes.Unauthenticated,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &pb.LoginRequest{
				Login:    &tt.login,
				Password: &tt.password,
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			if tt.status == codes.OK {
				userID := uuid.New()
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().Login(gomock.Any(), tt.login, tt.password).Return(&userID, nil)
				pgMock.EXPECT().SendHeader(gomock.Any(), gomock.Any()).Return(nil)

				server.Repository = pgMock
				resp, err := server.Login(context.Background(), req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.NotNil(t, resp)
				assert.NotEmpty(t, resp.GetUserId())
				assert.NotEmpty(t, resp.GetAccessToken())
				assert.NotEmpty(t, resp.GetRefreshToken())
			}

			if tt.status == codes.Unauthenticated {
				pgMock := mock.NewMockRepository(ctrl)
				pgMock.EXPECT().Login(gomock.Any(), tt.login, tt.password).Return(nil, customError.ErrInvalidCredentials)

				server.Repository = pgMock
				resp, err := server.Login(context.Background(), req)
				if st, ok := status.FromError(err); ok {
					assert.Equal(t, tt.status, st.Code())
				}

				assert.Nil(t, resp)
			}
		})
	}
}
