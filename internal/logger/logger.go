package logger

import (
	"os"

	"github.com/sirupsen/logrus"
	"bsmart-backend-challenge/internal/config"
)

var Log *logrus.Logger

func Init(cfg *config.LoggerConfig) {
	Log = logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	Log.SetLevel(level)

	// Set log format
	if cfg.Format == "json" {
		Log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		Log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	// Set output
	Log.SetOutput(os.Stdout)
}

func GetLogger() *logrus.Logger {
	if Log == nil {
		// Initialize with default config if not initialized
		Log = logrus.New()
		Log.SetLevel(logrus.InfoLevel)
		Log.SetFormatter(&logrus.JSONFormatter{})
	}
	return Log
}