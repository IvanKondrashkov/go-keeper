package server

import (
	"fmt"
	"time"

	"github.com/IvanKondrashkov/go-keeper/internal/utils/config"

	"github.com/caarlos0/env/v6"
)

// Config содержит конфигурационные параметры сервера приложения,
// которые могут быть установлены через переменные окружения.
type Config struct {
	S3Config
	ServerAddressGrpc string `env:"SERVER_ADDRESS_GRPC"` // Адрес сервера gRPC в формате host:port
	LogLevel          string `env:"LOG_LEVEL"`           // Уровень логирования (DEBUG, INFO, WARN, ERROR)
	DatabaseDSN       string `env:"DATABASE_DSN"`        // DSN для подключения к БД
	AuthKey           string `env:"AUTH_KEY"`            // Ключ для аутентификации
	PathKey           string `env:"PATH_KEY"`            // Путь до ключа TLS
	PathCert          string `env:"PATH_CERT"`           // Путь до сертификата TLS

	TerminationTimeout int  `env:"TERMINATION_TIMEOUT"` // Таймаут завершения работы (в секундах)
	EnableHTTPS        bool `env:"ENABLE_HTTPS"`        // Включение защищенного протокола
}

// S3Config содержит конфигурационные параметры для работы с S3 Yandex Cloud
type S3Config struct {
	AwsEndpoint string `env:"AWS_ENDPOINT"` // URL, точка доступа
	AwsBucket   string `env:"AWS_BUCKET"`   // Название бакета
	AwsID       string `env:"AWS_ID"`       // ID бакета
	AwsKey      string `env:"AWS_KEY"`      // Ключ бакета
}

// Глобальные переменные конфигурации со значениями по умолчанию
var (
	ServerAddressGrpc = "localhost:8080"
	LogLevel          = "INFO"
	DatabaseDSN       = ""
	AuthKey           = []byte("6368616e676520746869732070617373776f726420746f206120736563726574")
	AwsEndpoint       = ""
	AwsBucket         = ""
	AwsID             = ""
	AwsKey            = ""
	PathKey           = "cert/server.key"
	PathCert          = "cert/server.crt"

	TerminationTimeout = time.Second * 30
	EnableHTTPS        = false
)

// ParseConfig загружает конфигурацию приложения из:
// 1. Переменных окружения
// 2. Значений по умолчанию
//
// Возвращает ошибку если не удалось распарсить конфигурацию.
func ParseConfig() error {
	var envCfg Config
	err := env.Parse(&envCfg)
	if err != nil {
		return fmt.Errorf("config server parse error: %w", err)
	}
	applyEnvConfig(envCfg)
	return err
}

// applyEnvConfig применяет значения из Env конфигурации
func applyEnvConfig(envCfg Config) {
	config.ApplyEnvStrIfEmpty(&ServerAddressGrpc, envCfg.ServerAddressGrpc)
	config.ApplyEnvStrIfEmpty(&LogLevel, envCfg.LogLevel)
	config.ApplyEnvStrIfEmpty(&DatabaseDSN, envCfg.DatabaseDSN)
	config.ApplyEnvByteIfEmpty(&AuthKey, envCfg.AuthKey)
	config.ApplyEnvStrIfEmpty(&PathKey, envCfg.PathKey)
	config.ApplyEnvStrIfEmpty(&PathCert, envCfg.PathCert)
	config.ApplyEnvStrIfEmpty(&AwsEndpoint, envCfg.AwsEndpoint)
	config.ApplyEnvStrIfEmpty(&AwsBucket, envCfg.AwsBucket)
	config.ApplyEnvStrIfEmpty(&AwsID, envCfg.AwsID)
	config.ApplyEnvStrIfEmpty(&AwsKey, envCfg.AwsKey)
	config.ApplyEnvDurationIfEmpty(&TerminationTimeout, envCfg.TerminationTimeout)
	config.ApplyEnvBollIfEmpty(&EnableHTTPS, envCfg.EnableHTTPS)
}
