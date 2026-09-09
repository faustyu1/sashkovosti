// Package config собирает настройки процесса из окружения.
//
// Каждый сайт — отдельный процесс со своим файлом окружения и своей базой.
// Ничего site-специфичного в коде нет: чтобы поднять издание знакомого,
// нужен второй .env и второй systemd-юнит, а не второй форк.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	SiteName string
	SiteURL  string

	DatabaseURL string
	HTTPAddr    string

	// Откуда браузеру разрешено ходить в API.
	CORSOrigins []string

	// Подпись Telegram Login проверяется этим токеном.
	TelegramBotToken string
	SessionTTL       time.Duration

	// Cookie сессии помечается Secure, если сайт работает по https.
	// Выводится из SITE_URL, отдельной переменной нет: рассогласование
	// этих двух настроек — источник неуловимых багов со входом.
	CookieSecure bool

	// Вход без Telegram — только для разработки. Telegram не умеет
	// возвращать пользователя на localhost, поэтому иначе локально
	// не проверить ни комментарии, ни модерацию.
	DevLogin bool

	// Сколько реплик один человек может оставить за минуту.
	CommentsPerMinute int

	// Куда складывать обложки. У каждого издания свой каталог, как и база.
	MediaDir string
}

// Load читает .env, если он есть, и затем окружение. Переменные окружения
// сильнее файла — на сервере файла может не быть вовсе.
func Load(envFile string) (Config, error) {
	if err := loadEnvFile(envFile); err != nil {
		return Config{}, err
	}

	cfg := Config{
		SiteName:         env("SITE_NAME", "Сашковости"),
		SiteURL:          env("SITE_URL", "http://localhost:4321"),
		DatabaseURL:      env("DATABASE_URL", ""),
		HTTPAddr:         env("HTTP_ADDR", ":8080"),
		CORSOrigins:      splitList(env("CORS_ORIGINS", "http://localhost:4321")),
		TelegramBotToken: env("TELEGRAM_BOT_TOKEN", ""),
	}

	ttl, err := time.ParseDuration(env("SESSION_TTL", "720h"))
	if err != nil {
		return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
	}
	cfg.SessionTTL = ttl

	rate, err := strconv.Atoi(env("COMMENTS_PER_MINUTE", "5"))
	if err != nil || rate <= 0 {
		return Config{}, fmt.Errorf("COMMENTS_PER_MINUTE: ожидалось положительное число, получено %q",
			env("COMMENTS_PER_MINUTE", ""))
	}
	cfg.CommentsPerMinute = rate

	cfg.MediaDir = env("MEDIA_DIR", "./media")
	cfg.CookieSecure = strings.HasPrefix(cfg.SiteURL, "https://")
	cfg.DevLogin = env("DEV_LOGIN", "") == "true"

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("не задан DATABASE_URL")
	}
	// Защита от самой дорогой опечатки: вход без пароля на боевом сайте.
	if cfg.DevLogin && cfg.CookieSecure {
		return Config{}, errors.New("DEV_LOGIN=true при https в SITE_URL: это вход без проверки, на боевом сайте так нельзя")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// loadEnvFile понимает ровно то, что нужно: KEY=value, кавычки, комментарии.
func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
