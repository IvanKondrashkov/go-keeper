package grpc

import (
	"context"
	"errors"
	"net"

	"github.com/IvanKondrashkov/go-keeper/internal/config/server"
	"github.com/IvanKondrashkov/go-keeper/internal/models"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
	"github.com/IvanKondrashkov/go-keeper/internal/service/grpc/interceptors/auth"
	log "github.com/IvanKondrashkov/go-keeper/internal/service/grpc/interceptors/logger"
	customError "github.com/IvanKondrashkov/go-keeper/internal/storage"
	"github.com/IvanKondrashkov/go-keeper/internal/utils/data"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

// Register регистрация пользователя, gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: логин и пароль RegisterRequest
// Возвращает:
// - RegisterResponse или ошибку, если пользователь уже существует (ErrLoginAlreadyExists) или возникли проблемы при сохранении
func (s *Server) Register(ctx context.Context, in *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	tx, err := s.Repository.BeginTx(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Open transactional error!")
	}

	userID, err := s.Repository.Register(ctx, tx, in.GetLogin(), in.GetPassword())
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		switch {
		case errors.Is(err, customError.ErrLoginAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "User already exists error!")
		default:
			return nil, status.Error(codes.Internal, "Register user error!")
		}
	}

	UserID := userID.String()
	return &pb.RegisterResponse{
		UserId: &UserID,
	}, s.Repository.Commit(ctx, tx)
}

// Login аутентификация и авторизация пользователя, gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: логин и пароль LoginRequest
// Возвращает:
// - LoginResponse или ошибку, если данные не валидны (ErrInvalidCredentials) или возникли проблемы при авторизации
func (s *Server) Login(ctx context.Context, in *pb.LoginRequest) (*pb.LoginResponse, error) {
	userID, err := s.Repository.Login(ctx, in.GetLogin(), in.GetPassword())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Failed to authenticate user!")
	}

	accessToken, refreshToken, err := auth.GenerateTokens(*userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to generate tokens!")
	}

	err = s.Repository.SendHeader(ctx, *accessToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to send auth header!")
	}

	UserID := userID.String()
	return &pb.LoginResponse{
		UserId:       &UserID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, err
}

// RefreshToken перевыпуск токена пользователя, gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: токен refresh RefreshTokenRequest
// Возвращает:
// - RefreshTokenResponse или ошибку, если токен не валиден (ErrInvalidToken) или возникли проблемы при перевыпуске токена
func (s *Server) RefreshToken(ctx context.Context, in *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	userID, err := auth.ValidateToken(in.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Failed to generate tokens!")
	}

	accessToken, refreshToken, err := auth.GenerateTokens(*userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to generate tokens!")
	}

	err = s.Repository.SendHeader(ctx, *accessToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to send auth header!")
	}

	return &pb.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, err
}

// StoreData сохраняет данные пользователя (login, text, card, binary) в зашифрованном виде, gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: данные StoreDataRequest
// Возвращает:
// - StoreDataResponse или ошибку, если возникли проблемы при сохранении данных
func (s *Server) StoreData(ctx context.Context, in *pb.StoreDataRequest) (*pb.StoreDataResponse, error) {
	tx, err := s.Repository.BeginTx(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Open transactional error!")
	}

	var bytea []byte
	var objectKey string
	switch in.GetType() {
	case pb.DataType_BINARY:
		objectKey, err = s.S3Repository.StoreBinaryData(ctx, in.GetData().GetBinary())
		if err != nil {
			_ = s.Repository.Rollback(ctx, tx)
			return nil, status.Error(codes.Internal, "Failed to store binary data!")
		}
		bytea = []byte(objectKey)
	default:
		bytea, err = data.SerializeData(in.GetType(), in.GetData())
		if err != nil {
			_ = s.Repository.Rollback(ctx, tx)
			return nil, status.Error(codes.Internal, "Failed to serialize data!")
		}
	}

	userID := auth.GetContextUserID(ctx)
	encryptionKey := s.CryptoManager.DeriveKey(server.AuthKey, []byte(userID.String()))
	encryptedData, err := s.CryptoManager.EncryptData(bytea, encryptionKey)
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		return nil, status.Error(codes.Internal, "Failed to encrypt data!")
	}

	record := &models.DataRecord{
		ID:            uuid.MustParse(in.GetRecordId()),
		UserID:        *userID,
		Type:          in.GetType(),
		EncryptedData: encryptedData,
	}

	id, err := s.Repository.StoreData(ctx, tx, record)
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		return nil, status.Error(codes.Internal, "Failed to store data!")
	}

	if err = s.Repository.Commit(ctx, tx); err != nil {
		if in.GetType() == pb.DataType_BINARY {
			err = s.S3Repository.DeleteBinaryData(context.Background(), objectKey)
			if err != nil {
				return nil, status.Error(codes.Internal, "Failed to remove binary data!")
			}
		}
		return nil, status.Error(codes.Internal, "Failed to commit transaction!")
	}

	RecordID := id.String()
	return &pb.StoreDataResponse{
		RecordId: &RecordID,
	}, err
}

// GetData получает данные пользователя (login, text, card, binary) в дешифрованном виде, gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: идентификатор записи GetDataRequest
// Возвращает:
// - GetDataResponse или ошибку, если данных не обнаружено (ErrEntityNotFound) или возникли проблемы при получении данных
func (s *Server) GetData(ctx context.Context, in *pb.GetDataRequest) (*pb.GetDataResponse, error) {
	userID := auth.GetContextUserID(ctx)
	record, err := s.Repository.GetData(ctx, *userID, uuid.MustParse(in.GetRecordId()))
	if err != nil {
		switch {
		case errors.Is(err, customError.ErrEntityNotFound):
			return nil, status.Error(codes.NotFound, "Data not found!")
		default:
			return nil, status.Error(codes.Internal, "Data get error!")
		}
	}

	encryptionKey := s.CryptoManager.DeriveKey(server.AuthKey, []byte(userID.String()))
	decryptedData, err := s.CryptoManager.DecryptData(record.EncryptedData, encryptionKey)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to decrypt data!")
	}

	var bytea []byte
	if record.Type == pb.DataType_BINARY {
		objectKey := string(decryptedData)
		bytea, err = s.S3Repository.GetBinaryData(ctx, objectKey)
		if err != nil {
			return nil, status.Error(codes.Internal, "Failed to retrieve binary data!")
		}
		decryptedData = bytea
	}

	var dataContainer *pb.DataContainer
	dataContainer, err = data.DeserializeData(record.Type, decryptedData)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to deserialize data!")
	}

	return &pb.GetDataResponse{
		Record: models.DataRecordToDataRecordGrpc(record),
		Data:   dataContainer,
	}, err
}

// DeleteData удаляет данные пользователя (login, text, card, binary), gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: идентификатор записи DeleteDataRequest
// Возвращает:
// - DeleteDataRequest или ошибку, если данных не обнаружено (ErrEntityNotFound) или возникли проблемы при удалении данных
func (s *Server) DeleteData(ctx context.Context, in *pb.DeleteDataRequest) (*pb.DeleteDataResponse, error) {
	tx, err := s.Repository.BeginTx(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Open transactional error!")
	}

	userID := auth.GetContextUserID(ctx)
	record, err := s.Repository.GetData(ctx, *userID, uuid.MustParse(in.GetRecordId()))
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		switch {
		case errors.Is(err, customError.ErrEntityNotFound):
			return nil, status.Error(codes.NotFound, "Data not found!")
		default:
			return nil, status.Error(codes.Internal, "Data get error!")
		}
	}

	encryptionKey := s.CryptoManager.DeriveKey(server.AuthKey, []byte(userID.String()))
	decryptedData, err := s.CryptoManager.DecryptData(record.EncryptedData, encryptionKey)
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		return nil, status.Error(codes.Internal, "Failed to decrypt data!")
	}

	if record.Type == pb.DataType_BINARY {
		objectKey := string(decryptedData)
		err = s.S3Repository.DeleteBinaryData(ctx, objectKey)
		if err != nil {
			_ = s.Repository.Rollback(ctx, tx)
			return nil, status.Error(codes.Internal, "Failed to remove binary data!")
		}
	}

	err = s.Repository.DeleteData(ctx, tx, record.UserID, record.ID)
	if err != nil {
		_ = s.Repository.Rollback(ctx, tx)
		return nil, status.Error(codes.Internal, "Failed to remove data!")
	}
	return &pb.DeleteDataResponse{}, s.Repository.Commit(ctx, tx)
}

// Sync синхронизирует все данные пользователя (login, text, card, binary), gRPC обертка
// Принимает:
// - ctx: контекст с информацией о пользователе
// - in: SyncRequest
// Возвращает:
// - SyncResponse или ошибку, если данных не обнаружено (ErrEntityNotFound) или возникли проблемы при синхронизации данных
func (s *Server) Sync(ctx context.Context, in *pb.SyncRequest) (*pb.SyncResponse, error) {
	userID := auth.GetContextUserID(ctx)
	records, err := s.Repository.Sync(ctx, *userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to get server data!")
	}

	if len(records) == 0 {
		return nil, status.Error(codes.NotFound, "Data not found!")
	}

	var decryptedData []byte
	var dataResponses []*pb.GetDataResponse
	for _, record := range records {
		encryptionKey := s.CryptoManager.DeriveKey(server.AuthKey, []byte(userID.String()))
		decryptedData, err = s.CryptoManager.DecryptData(record.EncryptedData, encryptionKey)
		if err != nil {
			return nil, status.Error(codes.Internal, "Failed to decrypt data!")
		}

		var bytea []byte
		if record.Type == pb.DataType_BINARY {
			objectKey := string(decryptedData)
			bytea, err = s.S3Repository.GetBinaryData(ctx, objectKey)
			if err != nil {
				return nil, status.Error(codes.Internal, "Failed to retrieve binary data!")
			}
			decryptedData = bytea
		}

		var dataContainer *pb.DataContainer
		dataContainer, err = data.DeserializeData(record.Type, decryptedData)
		if err != nil {
			return nil, status.Error(codes.Internal, "Failed to deserialize data!")
		}

		dataResponse := &pb.GetDataResponse{
			Record: models.DataRecordToDataRecordGrpc(record),
			Data:   dataContainer,
		}
		dataResponses = append(dataResponses, dataResponse)
	}

	return &pb.SyncResponse{
		Records: dataResponses,
	}, err
}

// Start запуск gRPC сервера
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", server.ServerAddressGrpc)
	if err != nil {
		return err
	}

	opts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(
			log.RequestLogger,
			auth.Authentication,
		),
	}

	if server.EnableHTTPS {
		creds, err := credentials.NewServerTLSFromFile(server.PathCert, server.PathKey)
		if err != nil {
			return err
		}
		opts = append(opts, grpc.Creds(creds))
	}

	s.server = grpc.NewServer(opts...)
	pb.RegisterGophKeeperServiceServer(s.server, s)

	return s.server.Serve(lis)
}

// Stop остановка gRPC сервера
func (s *Server) Stop() {
	s.server.GracefulStop()
}
