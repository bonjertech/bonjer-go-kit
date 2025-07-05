package options

import (
	"github.com/bonjertech/bonjer-gokit/pkg/bot"
	"github.com/bonjertech/bonjer-gokit/pkg/cache"
	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/bonjertech/bonjer-gokit/pkg/export"
	"github.com/bonjertech/bonjer-gokit/pkg/firebase"
	"github.com/bonjertech/bonjer-gokit/pkg/log"
	"github.com/bonjertech/bonjer-gokit/pkg/sql"
	"github.com/bonjertech/bonjer-gokit/pkg/storage"
	"github.com/bonjertech/bonjer-gokit/pkg/util"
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
