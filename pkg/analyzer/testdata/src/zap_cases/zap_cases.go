package zap_cases

import (
	"go.uber.org/zap"
)

func TestCases() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	sugar := logger.Sugar()

	logger.Info("Starting server")    // want `log message must start with a lowercase letter`
	logger.Error("Failed to connect") // want `log message must start with a lowercase letter`
	logger.Info("starting server")    // OK

	logger.Info("запуск сервера")      // want `log message must be in English only`
	logger.Error("ошибка подключения") // want `log message must be in English only`
	logger.Info("starting server")     // OK

	logger.Info("server started! 🚀") // want `log message must not contain emojis`
	logger.Error("connection failed!!!")     // want `log message must not contain consecutive punctuation marks`
	logger.Warn("warning...")               // want `log message must not contain consecutive punctuation marks`
	logger.Info("server started")           // OK

	logger.Info("user password: secret123")                              // want `log message may contain sensitive data \(keyword "password" found\)`
	logger.Error("token=abc123")                                         // want `log message may contain sensitive data \(keyword "token" found\)`
	password := "secret"                                                 //nolint
	logger.Info("user logged in", zap.String("password", password))     // want `log argument may expose sensitive data \(variable "password" matches keyword "password"\)`
	logger.Info("user logged in")                                        // OK

	sugar.Info("Starting server")    // want `log message must start with a lowercase letter`
	sugar.Error("Failed to connect") // want `log message must start with a lowercase letter`
	sugar.Infow("user logged in", "password", password) // OK
	sugar.Infow("user logged in")                       // OK
}
