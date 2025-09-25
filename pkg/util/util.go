package util

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/log"
)

type Util struct {
	log *log.Logger
}

func NewUtil(log *log.Logger) *Util {
	return &Util{
		log: log,
	}
}
