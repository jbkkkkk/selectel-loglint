package slog_cases

import (
	"context"
	"log/slog"
)

func TestCases() {
	slog.Info("Starting server")    // want `log message must start with a lowercase letter`
	slog.Error("Failed to connect") // want `log message must start with a lowercase letter`
	slog.Info("starting server")    // OK

	slog.Info("запуск сервера")      // want `log message must be in English only`
	slog.Error("ошибка подключения") // want `log message must be in English only`
	slog.Info("starting server")     // OK

	slog.Info("server started! 🚀")  // want `log message must not contain emojis`
	slog.Error("connection failed!!!")      // want `log message must not contain consecutive punctuation marks`
	slog.Warn("warning...")                 // want `log message must not contain consecutive punctuation marks`
	slog.Info("server started")             // OK

	slog.Info("user password: secret123")                  // want `log message may contain sensitive data \(keyword "password" found\)`
	slog.Error("token=abc123")                             // want `log message may contain sensitive data \(keyword "token" found\)`
	password := "secret"                                   //nolint
	slog.Info("user logged in", "password", password)     // want `log argument may expose sensitive data \(variable "password" matches keyword "password"\)`
	slog.Info("user logged in")                            // OK

	slog.Log(context.Background(), slog.LevelInfo, "Starting service") // want `log message must start with a lowercase letter`
	slog.Log(context.Background(), slog.LevelInfo, "starting service") // OK
}
