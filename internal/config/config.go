package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	AppEnvDev  = "dev"
	AppEnvProd = "prod"
)

type (
	Config struct {
		Host    string        `env:"SERVER_HOST" env-default:"0.0.0.0"`
		Port    int           `env:"SERVER_PORT" env-default:"8080"`
		AppEnv  string        `env:"APP_ENV" env-required:"true"`
		Timeout time.Duration `env:"SERVER_TIMEOUT" env-required:"true"`

		FrontendOrigin string `env:"FRONTEND_ORIGIN" env-required:"true"`
		RecommendationsAddr string `env:"RECOMMENDATIONS_ADDR"`
		RecommendationsTimeout time.Duration `env:"RECOMMENDATIONS_TIMEOUT"`

		PhotosBucketName string `env:"PHOTOS_BUCKET_NAME" env-default:"photos"`

		DatabaseHost     string `env:"POSTGRES_HOST" env-required:"true"`
		DatabasePort     int    `env:"POSTGRES_PORT" env-required:"true"`
		DatabaseUser     string `env:"POSTGRES_USER" env-required:"true"`
		DatabasePassword string `env:"POSTGRES_PASSWORD" env-required:"true"`
		DatabaseName     string `env:"POSTGRES_DB" env-required:"true"`

		AnalyticsDatabaseUser     string `env:"POSTGRES_ANALYTICS_USER" env-required:"true"`
		AnalyticsDatabasePassword string `env:"POSTGRES_ANALYTICS_PASSWORD" env-required:"true"`
		AnalyticsDatabaseName     string `env:"POSTGRES_ANALYTICS_DB" env-required:"true"`

		StorageHost     string `env:"MINIO_HOST" env-required:"true"`
		StoragePort     int    `env:"MINIO_DATA_PORT" env-required:"true"`
		StorageUser     string `env:"MINIO_USER" env-required:"true"`
		StoragePassword string `env:"MINIO_PASSWORD" env-required:"true"`

		JwtAccessSecret   string        `env:"JWT_ACCESS_SECRET" env-required:"true"`
		JwtRefreshSecret  string        `env:"JWT_REFRESH_SECRET" env-required:"true"`
		JwtAccessExpires  time.Duration `env:"JWT_ACCESS_EXPIRES" env-required:"true"`
		JwtRefreshExpires time.Duration `env:"JWT_REFRESH_EXPIRES" env-required:"true"`

		SmtpHost        string `env:"SMTP_HOST" env-required:"false"`
		SmtpUser        string `env:"SMTP_USER" env-required:"false"`
		SmtpPassword    string `env:"SMTP_PASSWORD" env-required:"false"`
		SmtpFromAddress string `env:"SMTP_FROM_ADDRESS" env-required:"false"`

		VerificationCode   string `env:"VERIFICATION_CODE" env-required:"true"`
		InitialPhotosQuota int    `env:"INITIAL_PHOTOS_QUOTA" env-default:"0"`

		KeySignerSecret   string        `env:"KEY_SIGNER_SECRET" env-required:"true"`
		FileAccessExpires time.Duration `env:"FILE_ACCESS_EXPIRES" env-required:"true"`
	}
)

func MustLoad() *Config {
	var config Config

	if err := cleanenv.ReadEnv(&config); err != nil {
		log.Fatalf("error reading config file: %s", err)
	}

	if config.AppEnv != AppEnvDev && config.AppEnv != AppEnvProd {
		log.Fatal("invalid APP_ENV value. must be dev or prod")
	}

	return &config
}
