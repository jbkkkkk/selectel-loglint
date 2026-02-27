package slog_cases

import (
	"context"
	"log/slog"
)

func TestCases() {
	slog.Info("Starting server")
	slog.Error("Failed to connect")
	slog.Info("starting server")
	
	slog.Info("запуск сервера")
	slog.Error("ошибка подключения")
	slog.Info("starting server")
	
	slog.Info("server started!🚀")
	slog.Error("connection failed!!!")
	slog.Warn("warning...")
	slog.Info("server started")
	
	slog.Info("user password: secret123")
	slog.Error("token=abc123")
	password := "secret"
	slog.Info("user authenticated", "password", password)
	slog.Info("user authenticated")

	slog.Log(context.Background(), slog.LevelInfo, "Starting service")
	slog.Log(context.Background(), slog.LevelInfo, "starting service")
}
