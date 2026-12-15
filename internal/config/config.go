package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort            string
	DBDriver           string
	DatabaseURL        string
	DBUser             string
	DBPass             string
	DBHost             string
	DBPort             string
	DBName             string
	DBSSLMode          string
	JWTSecret          string
	JWTExpiresIn       time.Duration
	CORSAllowedOrigins []string
	CookieSecure       bool
}

func Load() (*Config, error) {
	_ = godotenv.Load() // Load .env file, ignore error if not found

	expStr := getEnv("JWT_EXPIRES_IN", "24h")
	exp, err := time.ParseDuration(expStr)
	if err != nil {
		exp = 24 * time.Hour
	}

	jwtSecret := strings.TrimSpace(getEnv("JWT_SECRET", ""))
	if jwtSecret == "" {
		jwtSecret = "secret"
	}

	rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cookieSecure := strings.EqualFold(strings.TrimSpace(getEnv("COOKIE_SECURE", "false")), "true")

	appPort := strings.TrimSpace(getEnv("APP_PORT", ""))
	if appPort == "" {
		appPort = strings.TrimSpace(getEnv("PORT", "8080"))
	}

	databaseURL := strings.TrimSpace(getEnv("DATABASE_URL", ""))
	if databaseURL == "" {
		databaseURL = strings.TrimSpace(getEnv("POSTGRES_URL", ""))
	}

	dbDriver := strings.ToLower(strings.TrimSpace(getEnv("DB_DRIVER", "")))
	if dbDriver == "" {
		if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
			dbDriver = "postgres"
		} else {
			dbDriver = "mysql"
		}
	}

	dbPort := getEnv("DB_PORT", "")
	if dbPort == "" {
		if dbDriver == "postgres" || dbDriver == "postgresql" {
			dbPort = "5432"
		} else {
			dbPort = "3306"
		}
	}

	dbSSLMode := strings.TrimSpace(getEnv("DB_SSLMODE", ""))
	if dbSSLMode == "" {
		if dbDriver == "postgres" || dbDriver == "postgresql" {
			dbSSLMode = "require"
		} else {
			dbSSLMode = "disable"
		}
	}

	return &Config{
		AppPort:            appPort,
		DBDriver:           dbDriver,
		DatabaseURL:        databaseURL,
		DBUser:             getEnv("DB_USER", "root"),
		DBPass:             getEnv("DB_PASS", ""),
		DBHost:             getEnv("DB_HOST", "127.0.0.1"),
		DBPort:             dbPort,
		DBName:             getEnv("DB_NAME", "edulms_db"),
		DBSSLMode:          dbSSLMode,
		JWTSecret:          jwtSecret,
		JWTExpiresIn:       exp,
		CORSAllowedOrigins: origins,
		CookieSecure:       cookieSecure,
	}, nil
}

func (c *Config) IsPostgres() bool {
	return c.DBDriver == "postgres" || c.DBDriver == "postgresql"
}

func (c *Config) DSN() string {
	if c.IsPostgres() {
		if c.DatabaseURL != "" {
			if strings.Contains(c.DatabaseURL, "sslmode=") {
				return c.DatabaseURL
			}
			sep := "?"
			if strings.Contains(c.DatabaseURL, "?") {
				sep = "&"
			}
			return c.DatabaseURL + sep + "sslmode=" + c.DBSSLMode
		}
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
			c.DBHost, c.DBUser, c.DBPass, c.DBName, c.DBPort, c.DBSSLMode)
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
