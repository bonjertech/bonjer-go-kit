package sql

import (
	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/bonjertech/bonjer-gokit/pkg/log"
	"gorm.io/gorm"
)

type Sql struct {
	config *config.Env
	log    *log.Logger
	GormDb *gorm.DB
}

func NewSql(cfg *config.Env, log *log.Logger, gormDB *gorm.DB) *Sql {
	return &Sql{
		config: cfg,
		log:    log,
		GormDb: gormDB,
	}
}
