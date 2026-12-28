package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFromRequiresKeys(t *testing.T) {
	_, err := LoadFrom(func(string) string { return "" })
	if err == nil {
		t.Fatal("пустые ключи должны дать ошибку")
	}
}

func TestLoadFromExampleKeys(t *testing.T) {
	values := map[string]string{
		EnvTelegramBotToken:   "token",
		EnvGoogleClientID:     "id",
		EnvGoogleClientSecret: "secret",
		EnvGoogleRefreshToken: "refresh",
		EnvChromeProfileDir:   "/host/chrome",
		EnvPostgresHost:       "postgres",
		EnvPostgresPort:       "5432",
		EnvPostgresDB:         "ceo",
		EnvPostgresUser:       "ceo",
		EnvPostgresPassword:   "pass",
		EnvPostgresDataDir:    "/host/pg",
	}
	cfg, err := LoadFrom(func(key string) string { return values[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChromeDebugURL != "http://chrome:9222" {
		t.Fatalf("адрес отладки Chrome по умолчанию: %q", cfg.ChromeDebugURL)
	}
	if !strings.Contains(cfg.PostgresDSN(), "postgres:5432") {
		t.Fatalf("DSN: хост и порт должны войти в строку подключения")
	}
}

func TestEnvExampleListsKeys(t *testing.T) {
	path := filepath.Join("..", "..", ".env.example")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, key := range []string{
		EnvTelegramBotToken,
		EnvGoogleClientID,
		EnvGoogleClientSecret,
		EnvGoogleRefreshToken,
		EnvChromeProfileDir,
		EnvPostgresHost,
		EnvPostgresPort,
		EnvPostgresDB,
		EnvPostgresUser,
		EnvPostgresPassword,
		EnvPostgresDataDir,
	} {
		if !strings.Contains(text, key+"=") {
			t.Errorf("в .env.example нет ключа %s", key)
		}
	}
	if strings.Contains(strings.ToLower(text), "password=google") {
		t.Fatal("в образце не должно быть пароля Google")
	}
}
