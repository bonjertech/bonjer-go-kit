package sql

import (
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/bonjertech/bonjer-gokit/pkg/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm/logger"

	"gorm.io/gorm"
)

func ConnectPostgresql(cfg *config.Env, log *log.Logger) (gormDB *gorm.DB, err error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s TimeZone=UTC", cfg.DbHost, cfg.DbUsername, cfg.DbPassword, cfg.DbDatabase, cfg.DbPort)
	gormConfig := &gorm.Config{
		Logger: logger.New(log.Logrus, logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			Colorful:                  true,
			IgnoreRecordNotFoundError: true,
		}),
	}
	gormDB, err = gorm.Open(postgres.Open(dsn), gormConfig)
	return
}
