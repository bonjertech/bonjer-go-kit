package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Env struct {
	AppPort  string `env:"APP_PORT"`
	AppName  string `env:"APP_NAME"`
	AppDebug bool   `env:"APP_DEBUG"`
	AppEnv   string `env:"APP_ENV"`

	JwtSecret string `env:"JWT_SECRET"`

	DbConnection string `env:"DB_CONNECTION"`
	DbHost       string `env:"DB_HOST"`
	DbPort       string `env:"DB_PORT"`
	DbDatabase   string `env:"DB_DATABASE"`
	DbUsername   string `env:"DB_USERNAME"`
	DbPassword   string `env:"DB_PASSWORD"`

	MailHost     string `env:"MAIL_HOST"`
	MailPort     string `env:"MAIL_PORT"`
	MailUser     string `env:"MAIL_USER"`
	MailPassword string `env:"MAIL_PASSWORD"`
	MailFrom     string `env:"MAIL_FROM"`

	StorageHost       string `env:"STORAGE_HOST"`
	StoragePort       string `env:"STORAGE_PORT"`
	StorageAccessKey  string `env:"STORAGE_ACCESS_KEY"`
	StorageSecretKey  string `env:"STORAGE_SECRET_KEY"`
	StorageBucketName string `env:"STORAGE_BUCKET_NAME"`
	StorageUseSSL     bool   `env:"STORAGE_USE_SSL"`

	FirebaseMessagingAppUrl  string `env:"FIREBASE_MESSAGING_APP_URL"`
	FirebaseMessagingKeyPath string `env:"FIREBASE_MESSAGING_KEY_PATH"`

	RedisHost     string `env:"REDIS_HOST"`
	RedisPort     string `env:"REDIS_PORT"`
	RedisDatabase int    `env:"REDIS_DATABASE"`
	RedisUsername string `env:"REDIS_USERNAME"`
	RedisPassword string `env:"REDIS_PASSWORD"`

	MongodbHost     string `env:"MONGO_HOST"`
	MongodbPort     string `env:"MONGO_PORT"`
	MongodbUsername string `env:"MONGO_USERNAME"`
	MongodbPassword string `env:"MONGO_PASSWORD"`

	TiktokApiAppKey    string `env:"TIKTOK_API_APP_KEY"`
	TiktokApiAppSecret string `env:"TIKTOK_API_APP_SECRET"`

	ExternalHost         string `env:"EXTERNAL_HOST"`
	ExternalClientId     string `env:"EXTERNAL_CLIENT_ID"`
	ExternalClientSecret string `env:"EXTERNAL_CLIENT_SECRET"`

	TelegramBotToken  string `env:"TELEGRAM_BOT_TOKEN"`
	TelegramBotChatId int    `env:"TELEGRAM_BOT_CHAT_ID"`
}

// Load loads configuration from .env file and environment variables
func Load() *Env {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load("./.env")

	config := &Env{}

	// Set default values
	config.AppPort = config.GetEnvString("APP_PORT", "8080")
	config.AppEnv = config.GetEnvString("APP_ENV", "production")
	config.AppDebug = config.GetEnvAsBool("APP_DEBUG", false)

	// Load other configuration values
	config.AppName = config.GetEnvString("APP_NAME", "")
	config.JwtSecret = config.GetEnvString("JWT_SECRET", "")

	// Database configuration
	config.DbConnection = config.GetEnvString("DB_CONNECTION", "mysql")
	config.DbHost = config.GetEnvString("DB_HOST", "localhost")
	config.DbPort = config.GetEnvString("DB_PORT", "3306")
	config.DbDatabase = config.GetEnvString("DB_DATABASE", "")
	config.DbUsername = config.GetEnvString("DB_USERNAME", "")
	config.DbPassword = config.GetEnvString("DB_PASSWORD", "")

	// Mail configuration
	config.MailHost = config.GetEnvString("MAIL_HOST", "")
	config.MailPort = config.GetEnvString("MAIL_PORT", "587")
	config.MailUser = config.GetEnvString("MAIL_USER", "")
	config.MailPassword = config.GetEnvString("MAIL_PASSWORD", "")
	config.MailFrom = config.GetEnvString("MAIL_FROM", "")

	// Storage configuration
	config.StorageHost = config.GetEnvString("STORAGE_HOST", "")
	config.StoragePort = config.GetEnvString("STORAGE_PORT", "9000")
	config.StorageAccessKey = config.GetEnvString("STORAGE_ACCESS_KEY", "")
	config.StorageSecretKey = config.GetEnvString("STORAGE_SECRET_KEY", "")
	config.StorageBucketName = config.GetEnvString("STORAGE_BUCKET_NAME", "")
	config.StorageUseSSL = config.GetEnvAsBool("STORAGE_USE_SSL", false)

	// Firebase configuration
	config.FirebaseMessagingAppUrl = config.GetEnvString("FIREBASE_MESSAGING_APP_URL", "")
	config.FirebaseMessagingKeyPath = config.GetEnvString("FIREBASE_MESSAGING_KEY_PATH", "")

	// Redis configuration
	config.RedisHost = config.GetEnvString("REDIS_HOST", "localhost")
	config.RedisPort = config.GetEnvString("REDIS_PORT", "6379")
	config.RedisDatabase = config.GetEnvAsInt("REDIS_DATABASE", 0)
	config.RedisUsername = config.GetEnvString("REDIS_USERNAME", "")
	config.RedisPassword = config.GetEnvString("REDIS_PASSWORD", "")

	// MongoDB configuration
	config.MongodbHost = config.GetEnvString("MONGO_HOST", "localhost")
	config.MongodbPort = config.GetEnvString("MONGO_PORT", "27017")
	config.MongodbUsername = config.GetEnvString("MONGO_USERNAME", "")
	config.MongodbPassword = config.GetEnvString("MONGO_PASSWORD", "")

	// TikTok API configuration
	config.TiktokApiAppKey = config.GetEnvString("TIKTOK_API_APP_KEY", "")
	config.TiktokApiAppSecret = config.GetEnvString("TIKTOK_API_APP_SECRET", "")

	// External service configuration
	config.ExternalHost = config.GetEnvString("EXTERNAL_HOST", "")
	config.ExternalClientId = config.GetEnvString("EXTERNAL_CLIENT_ID", "")
	config.ExternalClientSecret = config.GetEnvString("EXTERNAL_CLIENT_SECRET", "")

	// Telegram configuration
	config.TelegramBotToken = config.GetEnvString("TELEGRAM_BOT_TOKEN", "")
	config.TelegramBotChatId = config.GetEnvAsInt("TELEGRAM_BOT_CHAT_ID", 0)

	// Validate required configuration
	if err := config.validateConfig(config); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	return config
}

// Helper functions

func (pkg *Env) GetEnvString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func (pkg *Env) GetEnvAsInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		log.Printf("Invalid value for %s, using default: %d", key, defaultValue)
		return defaultValue
	}
	return i
}

func (pkg *Env) GetEnvAsBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		log.Printf("Invalid value for %s, using default: %t", key, defaultValue)
		return defaultValue
	}
	return b
}

func (pkg *Env) validateConfig(cfg *Env) error {
	required := []struct {
		field string
		value string
	}{
		{"APP_NAME", cfg.AppName},
		{"JWT_SECRET", cfg.JwtSecret},
		{"DB_DATABASE", cfg.DbDatabase},
		{"DB_USERNAME", cfg.DbUsername},
	}

	var missing []string
	for _, req := range required {
		if req.value == "" {
			missing = append(missing, req.field)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}

	return nil
}
