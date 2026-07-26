package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Telegram TelegramConfig `mapstructure:"telegram"`
	DB       DBConfig       `mapstructure:"DB"`
	JWT      JWTConfig      `mapstructure:"JWT"`
}

type AppConfig struct {
	Env      string `mapstructure:"env"`
	Port     int    `mapstructure:"port"`
	LogLevel string `mapstructure:"log_level"`
}

type TelegramConfig struct {
	Token string `mapstructure:"bot_token"`
}

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	Expiration string `mapstructure:"expiration"`
}

func Load() *Config {
	v := viper.New()

	v.SetConfigFile(".env")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("app.env", "development")
	v.SetDefault("app.port", 8080)
	v.SetDefault("db.host", "localhost")
	v.SetDefault("db.port", 5432)

	// 1. Получаем оригинальную ошибку (без .Error())
	if err := viper.ReadInConfig(); err != nil {

		// 2. errors.As теперь сработает правильно, так как err — это честный интерфейс error
		var configFileNotFound viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFound) {
			slog.Info("Config file not found, using defaults")
		} else {
			// 3. Логируем критическую ошибку через slog и завершаем программу
			slog.Error("Failed to read config", "error", err)
			os.Exit(1)
		}
	}

	var cfg Config
	v.Unmarshal(&cfg)
	return &cfg
}
