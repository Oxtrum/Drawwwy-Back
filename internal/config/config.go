package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// dbURLOverride, when set (DATABASE_URL), overrides the DB_* parts
	// above entirely. Point it at Supabase's connection pooler (port
	// 6543) in serverless deployments so concurrent Lambda instances
	// don't exhaust Postgres' direct connection limit.
	dbURLOverride string

	// directDBURLOverride (DIRECT_DATABASE_URL) is used only for running
	// migrations. It must be a non-pooled (or session-pooled) connection:
	// golang-migrate needs advisory locks and multi-statement DDL that a
	// transaction-mode pooler like pgbouncer does not support. Falls back
	// to DatabaseURL() when unset, which is correct for local/non-pooled
	// Postgres.
	directDBURLOverride string

	// DBPoolMaxConns/DBPoolMinConns size the pgx pool. Defaults (20/2) fit
	// a long-lived server. In Lambda, where every concurrent container
	// holds its own pool against Supabase's connection limit, set these
	// low (e.g. 3/0) via env vars.
	DBPoolMaxConns int
	DBPoolMinConns int

	JWTSecret                     string
	JWTExpirationHours            int
	CollaborationTicketSecret     string
	CollaborationTicketTTLSeconds int
	AllowedOrigins                []string

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "drawwwydb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		dbURLOverride:       getEnv("DATABASE_URL", ""),
		directDBURLOverride: getEnv("DIRECT_DATABASE_URL", ""),

		DBPoolMaxConns: getEnvInt("DB_POOL_MAX_CONNS", 20),
		DBPoolMinConns: getEnvInt("DB_POOL_MIN_CONNS", 2),

		JWTSecret:                     getEnv("JWT_SECRET", "change-me-secret"),
		JWTExpirationHours:            getEnvInt("JWT_EXPIRATION_HOURS", 24),
		CollaborationTicketSecret:     getCollaborationTicketSecret(),
		CollaborationTicketTTLSeconds: getEnvInt("COLLAB_TICKET_TTL_SECONDS", 300),
		AllowedOrigins:                getEnvCSV("ALLOWED_ORIGINS", "http://localhost:5173"),

		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:5173/auth-callback"),
	}
}

func getCollaborationTicketSecret() string {
	if secret := os.Getenv("COLLAB_TICKET_SECRET"); secret != "" {
		return secret
	}
	if os.Getenv("NODE_ENV") == "production" {
		return ""
	}
	// Solo facilita las pruebas locales. Producción debe proporcionar un secreto
	// independiente del JWT de sesión mediante su gestor de secretos.
	return "drawwwy-local-collaboration-ticket-secret"
}

// DatabaseURL returns the connection string the app pool should use.
// DATABASE_URL, when set, wins outright (e.g. a Supabase pooler URL);
// otherwise it's built from the DB_* parts, for local Postgres.
func (c *Config) DatabaseURL() string {
	if c.dbURLOverride != "" {
		return c.dbURLOverride
	}
	return "postgres://" + c.DBUser + ":" + c.DBPassword +
		"@" + c.DBHost + ":" + c.DBPort +
		"/" + c.DBName + "?sslmode=" + c.DBSSLMode
}

// MigrationsDatabaseURL returns the connection string golang-migrate
// should use. It prefers DIRECT_DATABASE_URL (a non-pooled connection)
// and falls back to DatabaseURL() when unset.
func (c *Config) MigrationsDatabaseURL() string {
	if c.directDBURLOverride != "" {
		return c.directDBURLOverride
	}
	return c.DatabaseURL()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvCSV(key, fallback string) []string {
	value := getEnv(key, fallback)
	items := strings.Split(value, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}
