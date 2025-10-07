package grpc

import (
	"context"

	"github.com/IvanKondrashkov/go-keeper/internal/crypto"
	"github.com/IvanKondrashkov/go-keeper/internal/logger"
	"github.com/IvanKondrashkov/go-keeper/internal/models"
	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
)

// Runner интерфейс для работы с транзакциями
type Runner interface {
	// BeginTx начинает новую транзакцию
	BeginTx(ctx context.Context) (pgx.Tx, error)
	// Commit коммитит изменения
	Commit(ctx context.Context, tx pgx.Tx) error
	// Rollback откатывает транзакцию
	Rollback(ctx context.Context, tx pgx.Tx) error
}

// UserRepository интерфейс для пользовательских операций с данными
type UserRepository interface {
	Runner
	// Register регистрирует пользователя в системе
	Register(ctx context.Context, tx pgx.Tx, login, password string) (*uuid.UUID, error)
	// Login аутентификация и авторизация пользователя в системе
	Login(ctx context.Context, login, password string) (*uuid.UUID, error)
	// SendHeader отправляет токен заголовок на gRPC сервер
	SendHeader(ctx context.Context, token string) error
}

// Repository объединяет интерфейсы для работы с хранилищем данных
type Repository interface {
	UserRepository
	// StoreData сохраняет или обновляет данные (login, text, card, binary) для конкретного пользователя
	StoreData(ctx context.Context, tx pgx.Tx, record *models.DataRecord) (*uuid.UUID, error)
	// GetData получает данные (login, text, card, binary) для конкретного пользователя
	GetData(ctx context.Context, userID, recordID uuid.UUID) (*models.DataRecord, error)
	// DeleteData удаляет данные (login, text, card, binary) для конкретного пользователя
	DeleteData(ctx context.Context, tx pgx.Tx, userID, recordID uuid.UUID) error
	// Sync синхронизирует данные (login, text, card, binary) для конкретного пользователя
	Sync(ctx context.Context, userID uuid.UUID) ([]*models.DataRecord, error)
	// Close освобождает ресурсы хранилища
	Close()
}

// S3Repository интерфейс для пользовательских операций с S3 Yandex Cloud
type S3Repository interface {
	// StoreBinaryData сохраняет данные (binary) для конкретного пользователя
	StoreBinaryData(ctx context.Context, data []byte) (string, error)
	// GetBinaryData получает данные (binary) для конкретного пользователя
	GetBinaryData(ctx context.Context, objectKey string) ([]byte, error)
	// DeleteBinaryData удаляет данные (binary) для конкретного пользователя
	DeleteBinaryData(ctx context.Context, objectKey string) error
}

// Server представляет gRPC сервер
type Server struct {
	pb.UnimplementedGophKeeperServiceServer
	Logger        *logger.ZapLogger // Логгер для записи событий
	Repository    Repository        // Репозиторий для работы с данными
	S3Repository  S3Repository      // Репозиторий для работы с S3 Yandex Cloud
	CryptoManager *crypto.Crypto    // Менеджер шифрования
	server        *grpc.Server      // gRPC сервер
}

// NewServer создает новый экземпляр gRPC сервера
// Принимает:
// - zl: логгер
// - repository: реализация интерфейса Repository
// - s3Repository: реализация интерфейса S3Repository
// Возвращает инициализированный Server
func NewServer(zl *logger.ZapLogger, repository Repository, s3Repository S3Repository) *Server {
	return &Server{
		Logger:        zl,
		Repository:    repository,
		S3Repository:  s3Repository,
		CryptoManager: crypto.NewCrypto(),
	}
}
