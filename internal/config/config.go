package config

import "os"

type Config struct {
	Port           string
	PostgresDSN    string
	ClickHouseAddr string
	ClickHouseDB   string
	ClickHouseUser string
	ClickHousePass string
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		PostgresDSN:    getEnv("POSTGRES_DSN", "postgres://analytics:analytics@localhost:5432/analytics?sslmode=disable"),
		ClickHouseAddr: getEnv("CLICKHOUSE_ADDR", "localhost:9000"),
		ClickHouseDB:   getEnv("CLICKHOUSE_DB", "analytics"),
		ClickHouseUser: getEnv("CLICKHOUSE_USER", "analytics"),
		ClickHousePass: getEnv("CLICKHOUSE_PASSWORD", "analytics"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
