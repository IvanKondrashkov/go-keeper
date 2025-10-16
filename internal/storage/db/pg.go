package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/IvanKondrashkov/go-keeper/internal/models"
	"github.com/IvanKondrashkov/go-keeper/internal/service/grpc/interceptors/auth"
	customError "github.com/IvanKondrashkov/go-keeper/internal/storage"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// BeginTx начинает новую транзакцию в базе данных
// Возвращает pgx.Tx транзакцию или ошибку если транзакция не может быть начата
func (pg *Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return pg.pool.Begin(ctx)
}

// Commit сохраняет изменение в базе данных
// Возвращает ошибку если транзакция не может быть сохранена
func (pg *Repository) Commit(ctx context.Context, tx pgx.Tx) error {
	return tx.Commit(ctx)
}

// Rollback откатывает транзакцию в базе данных
// Возвращает ошибку если транзакция не может быть сохранена
func (pg *Repository) Rollback(ctx context.Context, tx pgx.Tx) error {
	return tx.Rollback(ctx)
}

// SendHeader отправляет заголовок на сервер gRPC
// Возвращает ошибку если заголовок не может быть отправлен
func (pg *Repository) SendHeader(ctx context.Context, token string) error {
	return auth.SendHeader(ctx, token)
}

// Register регистрация пользователя, сохранение в БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - tx: транзакцию
// - login: логин пользователя
// - password: пароль пользователя в зашифрованном виде
// Возвращает:
// - userID или ошибку, если пользователь уже существует (ErrLoginAlreadyExists) или возникли проблемы при сохранении
func (pg *Repository) Register(ctx context.Context, tx pgx.Tx, login, password string) (*uuid.UUID, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("register user error: %w", err)
	}

	query := `
	INSERT INTO users(id, login, password_hash)
	VALUES ($1, $2, $3) RETURNING id
	`

	var userID *uuid.UUID
	err = tx.QueryRow(ctx, query, uuid.New(), login, string(hashedPassword)).Scan(&userID)
	if err != nil {
		return nil, fmt.Errorf("register user error: %w", customError.ErrLoginAlreadyExists)
	}
	return userID, err
}

// Login аутентификация и авторизация пользователя, получение данных из БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - login: логин пользователя
// - password: пароль пользователя
// Возвращает:
// - userID или ошибку, если данные не валидны (ErrInvalidCredentials) или возникли проблемы при авторизации
func (pg *Repository) Login(ctx context.Context, login, password string) (*uuid.UUID, error) {
	query := `
	SELECT id, password_hash FROM users WHERE login = $1
	`

	var userID uuid.UUID
	var passwordHash string
	err := pg.pool.QueryRow(ctx, query, login).Scan(&userID, &passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("authenticate user error: %w", customError.ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("authenticate user error: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("authenticate user error: %w", customError.ErrInvalidCredentials)
	}
	return &userID, err
}

// StoreData сохраняет данные пользователя (login, text, card, binary) в зашифрованном виде, сохранение в БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - tx: транзакцию
// - record: данные пользователя
// Возвращает:
// - id записи или ошибку, если возникли проблемы при сохранении данных
func (pg *Repository) StoreData(ctx context.Context, tx pgx.Tx, record *models.DataRecord) (*uuid.UUID, error) {
	query := `
		INSERT INTO data_records(id, user_id, type, encrypted_data)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id, user_id)
		DO UPDATE SET 
    		type = EXCLUDED.type,
    		encrypted_data = EXCLUDED.encrypted_data,
    		updated_at = CURRENT_TIMESTAMP,
    		version = data_records.version + 1
		RETURNING id
	`

	var id uuid.UUID
	err := tx.QueryRow(ctx, query, record.ID, record.UserID, record.Type, record.EncryptedData).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("save data record error: %w", err)
	}
	return &id, err
}

// GetData получает данные пользователя (login, text, card, binary) в зашифрованном виде, получение данных из БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - userID: идентификатор пользователя
// - recordID: идентификатор записи
// Возвращает:
// - *models.DataRecord или ошибку, если данных не обнаружено (ErrEntityNotFound) или возникли проблемы при получении данных
func (pg *Repository) GetData(ctx context.Context, userID, recordID uuid.UUID) (*models.DataRecord, error) {
	query := `
	SELECT id, user_id, type, encrypted_data, created_at, updated_at, version
	FROM data_records WHERE user_id = $1 AND id = $2
	`

	var r models.DataRecord
	err := pg.pool.QueryRow(ctx, query, userID, recordID).Scan(
		&r.ID,
		&r.UserID,
		&r.Type,
		&r.EncryptedData,
		&r.CreatedAt,
		&r.UpdatedAt,
		&r.Version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get data record error: %w", customError.ErrEntityNotFound)
		}
		return nil, fmt.Errorf("get data error: %w", err)
	}
	return &r, err
}

// DeleteData удаляет данные пользователя (login, text, card, binary), удаление данных из БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - tx: транзакцию
// - userID: идентификатор пользователя
// - recordID: идентификатор записи
// Возвращает:
// - ошибку, если возникли проблемы при удалении данных
func (pg *Repository) DeleteData(ctx context.Context, tx pgx.Tx, userID, recordID uuid.UUID) error {
	query := `
	DELETE FROM data_records WHERE user_id = $1 AND id = $2
	`

	_, err := tx.Exec(ctx, query, userID, recordID)
	if err != nil {
		return fmt.Errorf("delete data records error: %w", err)
	}
	return err
}

// Sync синхронизирует все данные пользователя (login, text, card, binary), получение данных из БД PostgreSQL
// Принимает:
// - ctx: контекст с информацией о пользователе
// - userID: идентификатор пользователя
// Возвращает:
// - []*models.DataRecord или ошибку если возникли проблемы при синхронизации данных
func (pg *Repository) Sync(ctx context.Context, userID uuid.UUID) ([]*models.DataRecord, error) {
	query := `
	SELECT id, user_id, type, encrypted_data, created_at, updated_at, version
	FROM data_records WHERE user_id = $1
	ORDER BY updated_at DESC
	`

	rows, err := pg.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get all data records error: %w", err)
	}
	defer rows.Close()

	var data []*models.DataRecord
	for rows.Next() {
		var r models.DataRecord
		if err = rows.Scan(
			&r.ID,
			&r.UserID,
			&r.Type,
			&r.EncryptedData,
			&r.CreatedAt,
			&r.UpdatedAt,
			&r.Version); err != nil {
			return data, fmt.Errorf("get all data records error: %w", err)
		}
		data = append(data, &r)
	}
	return data, err
}

// Close освобождает ресурсы соединения с базой данных
func (pg *Repository) Close() {
	pg.pool.Close()
}
