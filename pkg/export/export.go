package export

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/log"
)

type Export struct {
	log *log.Logger
}

func NewExport(log *log.Logger) *Export {
	return &Export{
		log: log,
	}
}
