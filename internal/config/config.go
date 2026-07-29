package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	DefaultSMTPHost = "smtp.gmail.com"
	DefaultSMTPPort = 587
)

type Config struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
	From     string
	KindleTo string
}

type Overrides struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
	From     string
	KindleTo string
}

func Resolve(overrides Overrides) (Config, error) {
	username := firstNonEmpty(
		overrides.Username,
		os.Getenv("SEND_TO_KINDLE_SMTP_USERNAME"),
		os.Getenv("GOOGLE_SMTP_USERNAME"),
	)
	cfg := Config{
		SMTPHost: firstNonEmpty(overrides.SMTPHost, os.Getenv("SEND_TO_KINDLE_SMTP_HOST"), DefaultSMTPHost),
		SMTPPort: firstNonZero(overrides.SMTPPort, envInt("SEND_TO_KINDLE_SMTP_PORT"), DefaultSMTPPort),
		Username: username,
		Password: firstNonEmpty(
			overrides.Password,
			os.Getenv("SEND_TO_KINDLE_SMTP_PASSWORD"),
			os.Getenv("GOOGLE_SMTP_PASS"),
		),
		From:     firstNonEmpty(overrides.From, os.Getenv("SEND_TO_KINDLE_FROM"), username),
		KindleTo: firstNonEmpty(overrides.KindleTo, os.Getenv("SEND_TO_KINDLE_TO")),
	}
	if cfg.SMTPHost == "" {
		return Config{}, fmt.Errorf("SMTP host is required")
	}
	if cfg.SMTPPort <= 0 {
		return Config{}, fmt.Errorf("SMTP port must be positive")
	}
	if cfg.Username == "" {
		return Config{}, fmt.Errorf("SMTP username is required; set SEND_TO_KINDLE_SMTP_USERNAME")
	}
	if cfg.Password == "" {
		return Config{}, fmt.Errorf("SMTP password is required; set SEND_TO_KINDLE_SMTP_PASSWORD")
	}
	if cfg.From == "" {
		return Config{}, fmt.Errorf("from email is required; set SEND_TO_KINDLE_FROM")
	}
	if cfg.KindleTo == "" {
		return Config{}, fmt.Errorf("Kindle email is required; set SEND_TO_KINDLE_TO")
	}
	return cfg, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func firstNonZero(values ...int) int {
	for _, value := range values {
		if value != 0 {
			return value
		}
	}
	return 0
}

func envInt(name string) int {
	value := os.Getenv(name)
	if value == "" {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}
