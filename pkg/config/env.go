package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Env struct {
	AppPort  string
	AppName  string
	AppDebug bool
	AppEnv   string

	JwtSecret string

	DbConnection string
	DbHost       string
	DbPort       string
	DbDatabase   string
	DbUsername   string
	DbPassword   string

	MailHost     string
	MailPort     string
	MailUser     string
	MailPassword string
	MailFrom     string

	StorageHost       string
	StoragePort       string
	StorageAccessKey  string
	StorageSecretKey  string
	StorageBucketName string
	StorageUseSSL     bool

	FirebaseMessagingAppUrl  string
	FirebaseMessagingKeyPath string

	RedisHost     string
	RedisPort     string
	RedisDatabase int
	RedisUsername string
	RedisPassword string

	MongodbHost     string
	MongodbPort     string
	MongodbUsername string
	MongodbPassword string

	TiktokApiAppKey    string
	TiktokApiAppSecret string

	ExternalHost         string
	ExternalClientId     string
	ExternalClientSecret string

	TelegramBotToken  string
	TelegramBotChatId int
}

func Load() *Env {
	err := godotenv.Load("./.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	var config Env

	appName := os.Getenv("APP_NAME")
	config.AppName = appName
	appEnv := os.Getenv("APP_ENV")
	config.AppEnv = appEnv
	appDebug := os.Getenv("APP_DEBUG")
	config.AppDebug, _ = strconv.ParseBool(appDebug)
	appPort := os.Getenv("APP_PORT")
	config.AppPort = appPort

	jwtSecret := os.Getenv("JWT_SECRET")
	config.JwtSecret = jwtSecret

	dbConnection := os.Getenv("DB_CONNECTION")
	config.DbConnection = dbConnection
	dbHost := os.Getenv("DB_HOST")
	config.DbHost = dbHost
	dbPort := os.Getenv("DB_PORT")
	config.DbPort = dbPort
	dbDatabase := os.Getenv("DB_DATABASE")
	config.DbDatabase = dbDatabase
	dbUsername := os.Getenv("DB_USERNAME")
	config.DbUsername = dbUsername
	dbPassword := os.Getenv("DB_PASSWORD")
	config.DbPassword = dbPassword

	mailHost := os.Getenv("MAIL_HOST")
	config.MailHost = mailHost
	mailPort := os.Getenv("MAIL_PORT")
	config.MailPort = mailPort
	mailUser := os.Getenv("MAIL_USER")
	config.MailUser = mailUser
	mailPassword := os.Getenv("MAIL_PASSWORD")
	config.MailPassword = mailPassword
	mailFrom := os.Getenv("MAIL_FROM")
	config.MailFrom = mailFrom

	storageHost := os.Getenv("STORAGE_HOST")
	config.StorageHost = storageHost
	storagePort := os.Getenv("STORAGE_PORT")
	config.StoragePort = storagePort
	storageUseSSL := os.Getenv("STORAGE_USE_SSL")
	config.StorageUseSSL, _ = strconv.ParseBool(storageUseSSL)
	storageAccessKey := os.Getenv("STORAGE_ACCESS_KEY")
	config.StorageAccessKey = storageAccessKey
	storageSecretKey := os.Getenv("STORAGE_SECRET_KEY")
	config.StorageSecretKey = storageSecretKey
	storageBucketName := os.Getenv("STORAGE_BUCKET_NAME")
	config.StorageBucketName = storageBucketName

	config.FirebaseMessagingAppUrl = os.Getenv("FIREBASE_MESSAGING_APP_URL")
	config.FirebaseMessagingKeyPath = os.Getenv("FIREBASE_MESSAGING_KEY_PATH")

	rdbHost := os.Getenv("REDIS_HOST")
	config.RedisHost = rdbHost
	rdbPort := os.Getenv("REDIS_PORT")
	config.RedisPort = rdbPort
	rdbDatabase := os.Getenv("REDIS_DATABASE")
	config.RedisDatabase, _ = strconv.Atoi(rdbDatabase)
	rdbUsername := os.Getenv("REDIS_USERNAME")
	config.RedisUsername = rdbUsername
	rdbPassword := os.Getenv("REDIS_PASSWORD")
	config.RedisPassword = rdbPassword

	mongodbHost := os.Getenv("MONGO_HOST")
	config.MongodbHost = mongodbHost
	mongodbPort := os.Getenv("MONGO_PORT")
	config.MongodbPort = mongodbPort
	mongodbUsername := os.Getenv("MONGO_USERNAME")
	config.MongodbUsername = mongodbUsername
	mongodbPassword := os.Getenv("MONGO_PASSWORD")
	config.MongodbPassword = mongodbPassword

	config.TiktokApiAppKey = os.Getenv("TIKTOK_API_APP_KEY")
	config.TiktokApiAppSecret = os.Getenv("TIKTOK_API_APP_SECRET")

	config.ExternalHost = os.Getenv("EXTERNAL_HOST")
	config.ExternalClientId = os.Getenv("EXTERNAL_CLIENT_ID")
	config.ExternalClientSecret = os.Getenv("EXTERNAL_CLIENT_SECRET")

	config.TelegramBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	telegramBotChatId := os.Getenv("TELEGRAM_BOT_CHAT_ID")
	config.TelegramBotChatId, _ = strconv.Atoi(telegramBotChatId)

	return &config
}
