// Package env loads typed configuration structs from environment variables and .env files.
package env

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Options struct {
	EnvFiles []string
	Prefix   string
}

type Option func(*Options)

func WithEnvFiles(files ...string) Option {
	return func(o *Options) {
		o.EnvFiles = files
	}
}

func WithPrefix(prefix string) Option {
	return func(o *Options) {
		o.Prefix = prefix
	}
}

func LoadDotEnv(files ...string) error {
	if len(files) == 0 {
		files = []string{".env", "../.env", "../../.env"}
	}
	for _, f := range files {
		if fileExists(f) {
			if err := godotenv.Load(f); err == nil {
				return nil
			}
		}
	}
	return nil
}

func Load[T any](opts ...Option) (*T, error) {
	var cfg Options
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	_ = LoadDotEnv(cfg.EnvFiles...)

	var target T
	envOpts := env.Options{
		Prefix: cfg.Prefix,
	}

	if err := env.ParseWithOptions(&target, envOpts); err != nil {
		return nil, err
	}

	return &target, nil
}

func GetEnv(key, defaultVal string) string {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return defaultVal
	}
	return val
}

func GetEnvInt(key string, defaultVal int) int {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return defaultVal
	}
	return i
}

func GetEnvBool(key string, defaultVal bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		return defaultVal
	}
	return b
}

func GetEnvDuration(key string, defaultVal time.Duration) time.Duration {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		return defaultVal
	}
	return d
}

func GetEnvSlice(key string, defaultVal []string, sep string) []string {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return defaultVal
	}
	if sep == "" {
		sep = ","
	}
	parts := strings.Split(val, sep)
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
