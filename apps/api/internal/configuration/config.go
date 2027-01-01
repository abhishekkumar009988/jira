package configuration

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds validated backend environment configuration.
type Config struct {
	AppEnv                  string
	AppName                 string
	AppURL                  string
	APIPort                 int
	DatabaseURL             string
	DatabasePoolMax         int32
	DatabasePoolMin         int32
	RedisURL                string
	LogLevel                string
	AllowedOrigins          []string
	SessionSecret           string
	DataEncryptionKey       string
	CookieSecure            bool
	CookieDomain            string
	SMTPHost                string
	SMTPPort                int
	SMTPUser                string
	SMTPPass                string
	SMTPFrom                string
	GoogleClientID          string
	GoogleClientSecret      string
	MicrosoftClientID       string
	MicrosoftClientSecret   string
	MicrosoftTenantID       string
	GitHubClientID          string
	GitHubClientSecret      string
	WebAuthnRPID            string
	WebAuthnRPOrigins       []string
	AIServiceURL            string
	AIProvider              string
	OTelEndpoint            string
	ObjectStorageEndpoint   string
	ObjectStorageBucket     string
	FeatureFlags            map[string]bool
	DevDefaultOrgID         string
	DevDefaultUserID        string
	EnableDevIdentityHeader bool
	RequestTimeout          time.Duration
	MigrationsDir           string
	MaxRequestBodyBytes     int64
}

// IsDevOrTest returns true ONLY when explicitly running in development or testing mode.
func (c *Config) IsDevOrTest() bool {
	return c.AppEnv == "development" || c.AppEnv == "testing"
}

// Load reads configuration from environment variables and validates invariants.
func Load() (*Config, error) {
	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	switch appEnv {
	case "development", "testing", "staging", "production":
	default:
		return nil, fmt.Errorf("invalid APP_ENV %q: must be development, testing, staging, or production", appEnv)
	}

	port, err := getEnvInt("API_PORT", 8090)
	if err != nil || port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid API_PORT: must be 1..65535")
	}

	poolMax, err := getEnvInt("DATABASE_POOL_MAX", 20)
	if err != nil || poolMax < 1 || poolMax > 200 {
		return nil, fmt.Errorf("invalid DATABASE_POOL_MAX: must be 1..200")
	}
	poolMin, err := getEnvInt("DATABASE_POOL_MIN", 2)
	if err != nil || poolMin < 0 || poolMin > poolMax {
		return nil, fmt.Errorf("invalid DATABASE_POOL_MIN: must be 0..DATABASE_POOL_MAX")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if _, err := url.Parse(dbURL); err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	originsRaw := getEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	flags := map[string]bool{}
	for _, f := range strings.Split(getEnv("FEATURE_FLAGS", "kanban,projects,work_items,dashboards,search,notifications,realtime"), ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			flags[f] = true
		}
	}

	sessionSecret := os.Getenv("SESSION_SECRET")
	if (appEnv == "staging" || appEnv == "production") && len(sessionSecret) < 32 {
		return nil, fmt.Errorf("SESSION_SECRET must be at least 32 characters in %s", appEnv)
	}
	if sessionSecret == "" {
		// Ephemeral dev-only secret fallback when unset in development/testing.
		sessionSecret = "projectos-local-dev-ephemeral-session-secret-change-in-prod"
	}
	dataEncKey := getEnv("DATA_ENCRYPTION_KEY", sessionSecret)
	smtpPort, _ := getEnvInt("SMTP_PORT", 587)
	var rpOrigins []string
	for _, o := range strings.Split(getEnv("WEBAUTHN_RP_ORIGINS", originsRaw), ",") {
		if t := strings.TrimSpace(o); t != "" {
			rpOrigins = append(rpOrigins, t)
		}
	}

	cookieSecure := getEnvBool("COOKIE_SECURE", appEnv == "staging" || appEnv == "production")
	enableDevHeader := getEnvBool("ENABLE_DEV_IDENTITY_HEADER", appEnv == "development" || appEnv == "testing")
	if appEnv == "staging" || appEnv == "production" {
		// Fail closed: never honor dev identity headers outside dev/test.
		enableDevHeader = false
	}

	timeoutSec, _ := getEnvInt("REQUEST_TIMEOUT_SECONDS", 20)
	if timeoutSec <= 0 {
		timeoutSec = 20
	}

	cfg := &Config{
		AppEnv:                  appEnv,
		AppName:                 getEnv("APP_NAME", "ProjectOS"),
		AppURL:                  getEnv("APP_URL", "http://localhost:5173"),
		APIPort:                 port,
		DatabaseURL:             dbURL,
		DatabasePoolMax:         int32(poolMax),
		DatabasePoolMin:         int32(poolMin),
		RedisURL:                os.Getenv("REDIS_URL"),
		LogLevel:                strings.ToLower(getEnv("LOG_LEVEL", "info")),
		AllowedOrigins:          origins,
		SessionSecret:           sessionSecret,
		DataEncryptionKey:       dataEncKey,
		CookieSecure:            cookieSecure,
		CookieDomain:            os.Getenv("COOKIE_DOMAIN"),
		SMTPHost:                os.Getenv("SMTP_HOST"),
		SMTPPort:                smtpPort,
		SMTPUser:                os.Getenv("SMTP_USER"),
		SMTPPass:                os.Getenv("SMTP_PASS"),
		SMTPFrom:                getEnv("SMTP_FROM", "no-reply@projectos.local"),
		GoogleClientID:          os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:      os.Getenv("GOOGLE_CLIENT_SECRET"),
		MicrosoftClientID:       os.Getenv("MICROSOFT_CLIENT_ID"),
		MicrosoftClientSecret:   os.Getenv("MICROSOFT_CLIENT_SECRET"),
		MicrosoftTenantID:       getEnv("MICROSOFT_TENANT_ID", "common"),
		GitHubClientID:          os.Getenv("GITHUB_OAUTH_CLIENT_ID"),
		GitHubClientSecret:      os.Getenv("GITHUB_OAUTH_CLIENT_SECRET"),
		WebAuthnRPID:            getEnv("WEBAUTHN_RP_ID", "localhost"),
		WebAuthnRPOrigins:       rpOrigins,
		AIServiceURL:            getEnv("AI_SERVICE_URL", "http://localhost:8091"),
		AIProvider:              strings.ToLower(getEnv("AI_PROVIDER", "disabled")),
		OTelEndpoint:            os.Getenv("OPEN_TELEMETRY_ENDPOINT"),
		ObjectStorageEndpoint:   os.Getenv("OBJECT_STORAGE_ENDPOINT"),
		ObjectStorageBucket:     getEnv("OBJECT_STORAGE_BUCKET", "projectos-dev"),
		FeatureFlags:            flags,
		DevDefaultOrgID:         getEnv("DEV_DEFAULT_ORG_ID", "11111111-1111-4111-8111-111111111111"),
		DevDefaultUserID:        getEnv("DEV_DEFAULT_USER_ID", "22222222-2222-4222-8222-222222222201"),
		EnableDevIdentityHeader: enableDevHeader,
		RequestTimeout:          time.Duration(timeoutSec) * time.Second,
		MigrationsDir:           getEnv("MIGRATIONS_DIR", "../../database/migrations"),
		MaxRequestBodyBytes:     1 << 20, // 1 MiB
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}
