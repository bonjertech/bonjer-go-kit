package sql

import (
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/bonjertech/bonjer-gokit/pkg/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm/logger"

	"gorm.io/gorm"
)

func ConnectMysql(cfg *config.Env, log *log.Logger) (gormDB *gorm.DB, err error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC", cfg.DbUsername, cfg.DbPassword, cfg.DbHost, cfg.DbPort, cfg.DbDatabase)
	var gormConfig *gorm.Config
	if cfg.AppDebug {
		gormConfig = &gorm.Config{
			Logger: logger.New(log.Logrus, logger.Config{
				SlowThreshold: time.Second,
				LogLevel:      logger.Info,
				Colorful:      true,
			}),
		}
	} else {
		gormConfig = &gorm.Config{
			Logger: logger.New(log.Logrus, logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.Error,
				Colorful:                  true,
				IgnoreRecordNotFoundError: true,
			}),
		}
	}
	gormDB, err = gorm.Open(mysql.Open(dsn), gormConfig)
	return
}
