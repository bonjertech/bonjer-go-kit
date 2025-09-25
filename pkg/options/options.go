package options

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/bot"
	"github.com/bonjertech/bonjer-go-kit/pkg/cache"
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	"github.com/bonjertech/bonjer-go-kit/pkg/export"
	"github.com/bonjertech/bonjer-go-kit/pkg/firebase"
	"github.com/bonjertech/bonjer-go-kit/pkg/log"
	"github.com/bonjertech/bonjer-go-kit/pkg/sql"
	"github.com/bonjertech/bonjer-go-kit/pkg/storage"
	"github.com/bonjertech/bonjer-go-kit/pkg/util"
)

type (
	Options struct {
		Config   *config.Env
		Sql      *sql.Sql
		Log      *log.Logger
		Util     *util.Util
		Storage  *storage.Storage
		Firebase *firebase.Firebase
		Cache    *cache.Cache
		Export   *export.Export
		Bot      *bot.Bot
	}
)
