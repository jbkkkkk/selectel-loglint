package zap_cases

import (
	"go.uber.org/zap"
)

func TestCases() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	sugar := logger.Sugar()

	logger.Info("Starting server")
	logger.Error("Failed to connect")
	logger.Info("starting server")
	
	logger.Info("запуск сервера")
	logger.Error("ошибка подключения")
	logger.Info("starting server")
	
	logger.Info("server started!🚀")
	logger.Error("connection failed!!!")
	logger.Warn("warning...")
	logger.Info("server started")
	
	logger.Info("user password: secret123")
	logger.Error("token=abc123")
	password := "secret"
	logger.Info("user authenticated", zap.String("password", password))
	logger.Info("user authenticated")

	sugar.Info("Starting server")
	sugar.Error("Failed to connect")
	sugar.Infow("user authenticated", "password", password)
	sugar.Infow("user authenticated")
}