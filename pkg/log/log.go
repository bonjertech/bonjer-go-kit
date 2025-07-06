package log

import (
	"github.com/sirupsen/logrus"
)

type Logger struct {
	Logrus *logrus.Logger
}

func NewLogger(lgr *logrus.Logger) *Logger {
	
	return &Logger{
		Logrus: lgr,
	}
}
