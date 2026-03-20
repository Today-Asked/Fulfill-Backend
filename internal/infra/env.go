package infra

import (
	"bufio"
	"os"
	"strings"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
)

type env struct {
	values map[string]string
}

func NewEnv() (lib.Env, error) {
	values := map[string]string{}

	if file, err := os.Open(".env"); err == nil {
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

			values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
		}

		if err := scanner.Err(); err != nil {
			return nil, err
		}
	}

	return &env{values: values}, nil
}

func (e *env) get(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	if value := strings.TrimSpace(e.values[key]); value != "" {
		return value
	}
	return fallback
}

func (e *env) GetAppEnv() string  { return e.get("APP_ENV", "local") }
func (e *env) GetAppPort() string { return e.get("APP_PORT", "8080") }
func (e *env) GetDBHost() string  { return e.get("DB_HOST", "127.0.0.1") }
func (e *env) GetDBPort() string  { return e.get("DB_PORT", "5432") }
func (e *env) GetDBUser() string  { return e.get("DB_USER", "postgres") }
func (e *env) GetDBPass() string  { return e.get("DB_PASS", "") }
func (e *env) GetDBName() string  { return e.get("DB_NAME", "fulfill") }
func (e *env) GetDBSSLMode() string {
	return e.get("DB_SSLMODE", "disable")
}
