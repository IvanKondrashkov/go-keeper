package storage

import "errors"

// Пакет storage содержит определения ошибок хранилища
var (
	// ErrLoginAlreadyExists - возникает при попытке создать дублирующую сущность
	ErrLoginAlreadyExists = errors.New("login already exists")
	// ErrInvalidCredentials - возникает при передаче невалидных кредов пользователя
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidToken - возникает при передаче невалидного токена авторизации
	ErrInvalidToken = errors.New("invalid token")
	// ErrEntityNotFound - возникает при запросе несуществующей сущности
	ErrEntityNotFound = errors.New("entity not found")
)
