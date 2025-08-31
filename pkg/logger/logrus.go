package logger

import (
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

type Logger interface {
	Info(value any)
	Error(value any)
}

type logrusLogger struct {
	entry *logrus.Entry
}

func NewLogger(origin string) Logger {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetOutput(os.Stdout)

	entry := log.WithFields(logrus.Fields{
		"origin": origin,
	})

	return &logrusLogger{entry: entry}
}

func (l logrusLogger) Info(value any) {
	l.entry.WithFields(nil).WithTime(time.Now()).Info(value)
}

func (l logrusLogger) Error(value any) {
	l.entry.WithFields(nil).WithTime(time.Now()).Error(value)
}
