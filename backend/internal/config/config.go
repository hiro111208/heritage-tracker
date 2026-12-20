package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// Config holds process-wide runtime settings loaded from the environment.
type Config struct {
	AppEnv               string
	HTTPAddr             string
	DatabaseURL          string
	SupabaseURL          string
	JWTIssuer            string
	JWKSURL              string
	JWTAudience          string
	CORSAllowedOrigins   []string
	TestJWTPublicKeyPEM  string
	TestJWTPrivateKeyPEM string
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:               strings.TrimSpace(os.Getenv("APP_ENV")),
		HTTPAddr:             getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		SupabaseURL:          os.Getenv("SUPABASE_URL"),
		JWTIssuer:            os.Getenv("SUPABASE_JWT_ISSUER"),
		JWKSURL:              os.Getenv("SUPABASE_JWKS_URL"),
		JWTAudience:          getenv("SUPABASE_JWT_AUDIENCE", "authenticated"),
		CORSAllowedOrigins:   splitCSV(os.Getenv("CORS_ALLOWED_ORIGINS")),
		TestJWTPublicKeyPEM:  os.Getenv("TEST_JWT_PUBLIC_KEY_PEM"),
		TestJWTPrivateKeyPEM: os.Getenv("TEST_JWT_PRIVATE_KEY_PEM"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks required values and production key lockdown.
func (c Config) Validate() error {
	switch c.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		return fmt.Errorf("APP_ENV must be development, test, or production")
	}

	if strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("HTTP_ADDR is required")
	}
	if strings.TrimSpace(c.JWTAudience) == "" {
		return fmt.Errorf("SUPABASE_JWT_AUDIENCE is required")
	}
	if c.JWTAudience != "authenticated" {
		return fmt.Errorf("SUPABASE_JWT_AUDIENCE must be authenticated")
	}
	if strings.TrimSpace(c.JWTIssuer) == "" {
		return fmt.Errorf("SUPABASE_JWT_ISSUER is required")
	}

	hasTestKeys := strings.TrimSpace(c.TestJWTPublicKeyPEM) != "" || strings.TrimSpace(c.TestJWTPrivateKeyPEM) != ""
	if c.AppEnv == EnvProduction && hasTestKeys {
		return fmt.Errorf("test signing keys are not allowed when APP_ENV is production")
	}
	if hasTestKeys && c.AppEnv != EnvDevelopment && c.AppEnv != EnvTest {
		return fmt.Errorf("test signing keys are allowed only in development or test")
	}

	if c.AppEnv == EnvProduction {
		if strings.TrimSpace(c.JWTIssuer) == "" {
			return fmt.Errorf("SUPABASE_JWT_ISSUER is required in production")
		}
		if strings.TrimSpace(c.JWKSURL) == "" {
			return fmt.Errorf("SUPABASE_JWKS_URL is required in production")
		}
	}

	return nil
}

// AllowsTestKeys reports whether CI/local test signing keys may be used.
func (c Config) AllowsTestKeys() bool {
	return (c.AppEnv == EnvDevelopment || c.AppEnv == EnvTest) &&
		strings.TrimSpace(c.TestJWTPublicKeyPEM) != ""
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
