package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

func NewLogger(env string) *logrus.Logger {
	logger := logrus.New()

	logger.SetOutput(os.Stdout)

	if env == "development" {
		logger.SetLevel(logrus.InfoLevel)
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetLevel(logrus.DebugLevel)
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
			ForceColors:   true,
		})
	}

	return logger
}
