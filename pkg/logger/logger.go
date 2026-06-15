package logger

import (
	"log"

	"go.uber.org/zap"
)

// Log is a global variable to access the zap logger
var Log *zap.Logger

// Init initializes the application-wide zap logger
func Init() {
	var err error
	// For production, use zap.NewProduction()
	// For local dev, use zap.NewDevelopment() for colorized output
	Log, err = zap.NewDevelopment()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
	
	// Sets the global zap logger (accessible via zap.L())
	zap.ReplaceGlobals(Log)
}

// Sync flushes any buffered log entries
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
