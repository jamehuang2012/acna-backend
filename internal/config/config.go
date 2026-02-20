package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Host      string
	Port      int
	DBURL     string
	DBHost    string
	DBPort    int
	DBUser    string
	DBPass    string
	DBName    string
	DBSSL     string
	JWTSecret string
	JWTExpire time.Duration
	LogLevel  string
}

func Load() Config {
	loadDotEnv(".env")

	port, _ := strconv.Atoi(getEnv("SERVER_PORT", "9080"))
	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))
	expireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "720"))

	return Config{
		Host:      getEnv("SERVER_HOST", "0.0.0.0"),
		Port:      port,
		DBURL:     os.Getenv("DATABASE_URL"),
		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    dbPort,
		DBUser:    getEnv("DB_USER", "postgres"),
		DBPass:    getEnv("DB_PASSWORD", "postgres"),
		DBName:    getEnv("DB_NAME", "acna_db"),
		DBSSL:     getEnv("DB_SSLMODE", "disable"),
		JWTSecret: getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpire: time.Duration(expireHours) * time.Hour,
		LogLevel:  getEnv("LOG_LEVEL", "debug"),
	}
}

func (c Config) DatabaseDSN() string {
	if c.DBURL != "" {
		return c.DBURL
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPass, c.DBName, c.DBSSL)
}

func (c Config) ServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv(path string) {
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}

	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		// Keep OS-provided env vars higher priority than .env file values.
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
