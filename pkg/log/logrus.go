package log

import (
	"os"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	"github.com/sirupsen/logrus"
)

func NewLogrus(cfg *config.Env) (lgr *logrus.Logger) {
	lgr = logrus.New()
	if cfg.AppDebug {
		lgr.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
			ForceColors:   true,
			ForceQuote:    true,
		})
	} else {
		lgr.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	}
	lgr.SetReportCaller(true)
	lgr.SetOutput(os.Stdout)

	return
}
