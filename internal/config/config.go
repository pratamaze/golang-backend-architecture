// Package config reads application configuration and wires infrastructure.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAppAddr          = ":8080"
	defaultMaxOpenConns     = 25
	defaultMaxIdleConns     = 5
	defaultConnMaxLifetime  = 5 * time.Minute
	defaultHTTPReadTimeout  = 10 * time.Second
	defaultHTTPWriteTimeout = 10 * time.Second
	defaultLogLevel         = slog.LevelInfo
)

// Config contains all environment-based application settings.
type Config struct {
	AppAddr          string
	Database         DatabaseConfig
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration
	LogLevel         slog.Level
	Kafka            KafkaConfig
	Redis            RedisConfig
}

// DatabaseConfig configures PostgreSQL and its connection pool.
type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// KafkaConfig configures the optional Kafka connection.
type KafkaConfig struct {
	Enabled bool
	Brokers []string
	GroupID string
}

// RedisConfig configures the optional Redis connection.
type RedisConfig struct {
	Enabled bool
	Addr    string
}

// Load reads and validates configuration from environment variables.
func Load() (Config, error) {
	databaseURL, err := requiredEnv("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}

	maxOpenConns, err := intEnv("DB_MAX_OPEN_CONNS", defaultMaxOpenConns)
	if err != nil {
		return Config{}, err
	}
	if maxOpenConns < 1 {
		return Config{}, fmt.Errorf("DB_MAX_OPEN_CONNS must be greater than zero")
	}

	maxIdleConns, err := intEnv("DB_MAX_IDLE_CONNS", defaultMaxIdleConns)
	if err != nil {
		return Config{}, err
	}
	if maxIdleConns < 0 || maxIdleConns > maxOpenConns {
		return Config{}, fmt.Errorf("DB_MAX_IDLE_CONNS must be between zero and DB_MAX_OPEN_CONNS")
	}

	connMaxLifetime, err := durationEnv("DB_CONN_MAX_LIFETIME", defaultConnMaxLifetime)
	if err != nil {
		return Config{}, err
	}
	if connMaxLifetime <= 0 {
		return Config{}, fmt.Errorf("DB_CONN_MAX_LIFETIME must be greater than zero")
	}

	readTimeout, err := durationEnv("HTTP_READ_TIMEOUT", defaultHTTPReadTimeout)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := durationEnv("HTTP_WRITE_TIMEOUT", defaultHTTPWriteTimeout)
	if err != nil {
		return Config{}, err
	}
	if readTimeout <= 0 || writeTimeout <= 0 {
		return Config{}, fmt.Errorf("HTTP timeouts must be greater than zero")
	}

	logLevel, err := logLevelEnv("LOG_LEVEL", defaultLogLevel)
	if err != nil {
		return Config{}, err
	}

	kafkaEnabled, err := boolEnv("KAFKA_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	kafkaBrokers := splitEnv("KAFKA_BROKERS")
	kafkaGroupID := strings.TrimSpace(os.Getenv("KAFKA_GROUP_ID"))
	if kafkaEnabled && (len(kafkaBrokers) == 0 || kafkaGroupID == "") {
		return Config{}, fmt.Errorf("KAFKA_BROKERS and KAFKA_GROUP_ID are required when KAFKA_ENABLED=true")
	}

	redisEnabled, err := boolEnv("REDIS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	redisAddr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if redisEnabled && redisAddr == "" {
		return Config{}, fmt.Errorf("REDIS_ADDR is required when REDIS_ENABLED=true")
	}

	return Config{
		AppAddr: envOrDefault("APP_ADDR", defaultAppAddr),
		Database: DatabaseConfig{
			URL:             databaseURL,
			MaxOpenConns:    maxOpenConns,
			MaxIdleConns:    maxIdleConns,
			ConnMaxLifetime: connMaxLifetime,
		},
		HTTPReadTimeout:  readTimeout,
		HTTPWriteTimeout: writeTimeout,
		LogLevel:         logLevel,
		Kafka: KafkaConfig{
			Enabled: kafkaEnabled,
			Brokers: kafkaBrokers,
			GroupID: kafkaGroupID,
		},
		Redis: RedisConfig{
			Enabled: redisEnabled,
			Addr:    redisAddr,
		},
	}, nil
}

func requiredEnv(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func envOrDefault(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(name string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	return parsed, nil
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", name, err)
	}
	return parsed, nil
}

func boolEnv(name string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", name, err)
	}
	return parsed, nil
}

func logLevelEnv(name string, fallback slog.Level) (slog.Level, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return 0, fmt.Errorf("%s must be a valid slog level: %w", name, err)
	}
	return level, nil
}

func splitEnv(name string) []string {
	var values []string
	for _, value := range strings.Split(os.Getenv(name), ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}
