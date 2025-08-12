package logger

import (
	"io"
	"log/slog"
	"os"
)

// AppLogger is the global application logger instance using slog.Logger.
// It is initialized once via InitLogger and used throughout the application
// for structured, leveled logging.
var AppLogger *slog.Logger

// InitLogger configures the global logger to write text-formatted logs
//
// It sets the logging level to Info and above. If the log file cannot be
// opened, it logs an error but continues logging to stdout.
//
// After initialization, AppLogger is set as the default logger for the slog package.
func InitLogger() {
	writer := io.Writer(os.Stdout)

	textHandler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	AppLogger = slog.New(textHandler)
	slog.SetDefault(AppLogger)
}
