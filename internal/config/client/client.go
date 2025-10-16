package client

import (
	"fmt"
	"time"

	"github.com/IvanKondrashkov/go-keeper/internal/utils/config"

	"github.com/caarlos0/env/v6"
)

// Config содержит конфигурационные параметры клиента приложения,
// которые могут быть установлены через переменные окружения.
type Config struct {
	ClientAddressGrpc string `env:"CLIENT_ADDRESS_GRPC"` // Адрес клиента gRPC в формате host:port
	LogLevel          string `env:"LOG_LEVEL"`           // Уровень логирования (DEBUG, INFO, WARN, ERROR)
	PathCert          string `env:"PATH_CERT"`           // Путь до сертификата TLS
	EnableHTTPS       bool   `env:"ENABLE_HTTPS"`        // Включение защищенного протокола

	TerminationTimeout int `env:"TERMINATION_TIMEOUT"` // Таймаут завершения работы (в секундах)
}

// Глобальные переменные конфигурации со значениями по умолчанию
var (
	ClientAddressGrpc = "localhost:8080"
	LogLevel          = "INFO"
	PathCert          = "cert/server.crt"
	EnableHTTPS       = false

	TerminationTimeout = time.Second * 30
)

// ParseConfig загружает конфигурацию приложения из:
// 1. Переменных окружения
// 2. Значений по умолчанию
// Возвращает ошибку если не удалось распарсить конфигурацию.
func ParseConfig() error {
	var envCfg Config
	err := env.Parse(&envCfg)
	if err != nil {
		return fmt.Errorf("config client parse error: %w", err)
	}
	applyEnvConfig(envCfg)
	return err
}

// applyEnvConfig применяет значения из Env конфигурации
func applyEnvConfig(envCfg Config) {
	config.ApplyEnvStrIfEmpty(&ClientAddressGrpc, envCfg.ClientAddressGrpc)
	config.ApplyEnvStrIfEmpty(&LogLevel, envCfg.LogLevel)
	config.ApplyEnvStrIfEmpty(&PathCert, envCfg.PathCert)
	config.ApplyEnvBollIfEmpty(&EnableHTTPS, envCfg.EnableHTTPS)
	config.ApplyEnvDurationIfEmpty(&TerminationTimeout, envCfg.TerminationTimeout)
}
