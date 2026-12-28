// Package config читает настройки бота из окружения.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Имена ключей совпадают с `.env.example`.
const (
	EnvTelegramBotToken   = "TELEGRAM_BOT_TOKEN"
	EnvGoogleClientID     = "GOOGLE_CLIENT_ID"
	EnvGoogleClientSecret = "GOOGLE_CLIENT_SECRET"
	EnvGoogleRefreshToken = "GOOGLE_REFRESH_TOKEN"
	EnvChromeProfileDir   = "CHROME_PROFILE_DIR"
	EnvPostgresHost       = "POSTGRES_HOST"
	EnvPostgresPort       = "POSTGRES_PORT"
	EnvPostgresDB         = "POSTGRES_DB"
	EnvPostgresUser       = "POSTGRES_USER"
	EnvPostgresPassword   = "POSTGRES_PASSWORD"
	EnvPostgresDataDir    = "POSTGRES_DATA_DIR"
	EnvChromeDebugURL     = "CHROME_DEBUG_URL"
)

// Config — значения запуска. Пароль Google сюда не входит.
type Config struct {
	TelegramBotToken   string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRefreshToken string
	ChromeProfileDir   string
	PostgresHost       string
	PostgresPort       string
	PostgresDB         string
	PostgresUser       string
	PostgresPassword   string
	PostgresDataDir    string
	ChromeDebugURL     string
}

// Load читает окружение процесса.
func Load() (Config, error) {
	return LoadFrom(os.Getenv)
}

// LoadFrom читает ключи через переданную функцию. Нужна тестам.
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		TelegramBotToken:   strings.TrimSpace(getenv(EnvTelegramBotToken)),
		GoogleClientID:     strings.TrimSpace(getenv(EnvGoogleClientID)),
		GoogleClientSecret: strings.TrimSpace(getenv(EnvGoogleClientSecret)),
		GoogleRefreshToken: strings.TrimSpace(getenv(EnvGoogleRefreshToken)),
		ChromeProfileDir:   strings.TrimSpace(getenv(EnvChromeProfileDir)),
		PostgresHost:       strings.TrimSpace(getenv(EnvPostgresHost)),
		PostgresPort:       strings.TrimSpace(getenv(EnvPostgresPort)),
		PostgresDB:         strings.TrimSpace(getenv(EnvPostgresDB)),
		PostgresUser:       strings.TrimSpace(getenv(EnvPostgresUser)),
		PostgresPassword:   getenv(EnvPostgresPassword),
		PostgresDataDir:    strings.TrimSpace(getenv(EnvPostgresDataDir)),
		ChromeDebugURL:     strings.TrimSpace(getenv(EnvChromeDebugURL)),
	}
	if cfg.ChromeDebugURL == "" {
		cfg.ChromeDebugURL = "http://chrome:9222"
	}
	required := []struct {
		key, value string
	}{
		{EnvTelegramBotToken, cfg.TelegramBotToken},
		{EnvGoogleClientID, cfg.GoogleClientID},
		{EnvGoogleClientSecret, cfg.GoogleClientSecret},
		{EnvGoogleRefreshToken, cfg.GoogleRefreshToken},
		{EnvChromeProfileDir, cfg.ChromeProfileDir},
		{EnvPostgresHost, cfg.PostgresHost},
		{EnvPostgresPort, cfg.PostgresPort},
		{EnvPostgresDB, cfg.PostgresDB},
		{EnvPostgresUser, cfg.PostgresUser},
		{EnvPostgresPassword, cfg.PostgresPassword},
		{EnvPostgresDataDir, cfg.PostgresDataDir},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return Config{}, fmt.Errorf("не задан %s", item.key)
		}
	}
	return cfg, nil
}

// PostgresDSN собирает строку подключения без записи её в журнал.
func (c Config) PostgresDSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.PostgresUser, c.PostgresPassword),
		Host:   c.PostgresHost + ":" + c.PostgresPort,
		Path:   "/" + c.PostgresDB,
	}
	return u.String()
}
