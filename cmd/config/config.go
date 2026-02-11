package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Database struct {
	Username     string `env:"DB_USERNAME"`
	Password     string `env:"DB_PASSWORD"`
	Host         string `env:"DB_HOST"`
	Port         string `env:"DB_PORT"`
	DatabaseName string `env:"DB_DATABASE_NAME"`
	SSLMode      string `env:"DB_SSL_MODE"`
	Migrate      bool   `env:"DB_MIGRATE"`
	MigratePath  string `env:"DB_MIGRATE_PATH"`
}

func (db Database) ConnStr() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		db.Username,
		db.Password,
		db.Host,
		db.Port,
		db.DatabaseName,
		db.SSLMode,
	)
}

type Redis struct {
	Host string `env:"REDIS_HOST"`
	Port string `env:"REDIS_PORT"`
}

type Config struct {
	HTTPPort string `env:"HTTP_PORT"`
	Database
	Redis
}

func loadConfigError(err error) error {
	return fmt.Errorf("loading config error: %v", err)
}

func Load(fileNames ...string) (Config, error) {
	err := godotenv.Load(fileNames...)
	if err != nil {
		return Config{}, loadConfigError(err)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, loadConfigError(err)
	}

	return cfg, nil
}
