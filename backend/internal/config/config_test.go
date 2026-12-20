package config

import (
	"os"
	"testing"
)

func TestLoadDefaultsAndRequiredDatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SUPABASE_JWT_ISSUER", "https://example.supabase.co/auth/v1")
	t.Setenv("SUPABASE_JWT_AUDIENCE", "")
	t.Setenv("TEST_JWT_PUBLIC_KEY_PEM", "")
	t.Setenv("TEST_JWT_PRIVATE_KEY_PEM", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}

	t.Setenv("DATABASE_URL", "postgres://heritage:heritage@localhost:5432/heritage?sslmode=disable")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppEnv != EnvDevelopment {
		t.Fatalf("AppEnv = %q, want %q", cfg.AppEnv, EnvDevelopment)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.JWTAudience != "authenticated" {
		t.Fatalf("JWTAudience = %q, want authenticated", cfg.JWTAudience)
	}
}

func TestProductionRefusesTestSigningKeys(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("SUPABASE_JWT_ISSUER", "https://example.supabase.co/auth/v1")
	t.Setenv("SUPABASE_JWKS_URL", "https://example.supabase.co/auth/v1/.well-known/jwks.json")
	t.Setenv("TEST_JWT_PUBLIC_KEY_PEM", "public")
	t.Setenv("TEST_JWT_PRIVATE_KEY_PEM", "private")

	if _, err := Load(); err == nil {
		t.Fatal("expected production config to refuse test signing keys")
	}
}

func TestDevelopmentAllowsTestSigningKeys(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("SUPABASE_JWT_ISSUER", "https://example.supabase.co/auth/v1")
	t.Setenv("TEST_JWT_PUBLIC_KEY_PEM", "public")
	t.Setenv("TEST_JWT_PRIVATE_KEY_PEM", "private")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.AllowsTestKeys() {
		t.Fatal("expected development config to allow test signing keys")
	}
}

func TestCORSOriginsAreSplitAndTrimmed(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("SUPABASE_JWT_ISSUER", "https://example.supabase.co/auth/v1")
	t.Setenv("CORS_ALLOWED_ORIGINS", " http://localhost:5173, http://localhost:4173 ")
	t.Setenv("TEST_JWT_PUBLIC_KEY_PEM", "")
	t.Setenv("TEST_JWT_PRIVATE_KEY_PEM", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("CORSAllowedOrigins = %#v", cfg.CORSAllowedOrigins)
	}
	if cfg.CORSAllowedOrigins[0] != "http://localhost:5173" || cfg.CORSAllowedOrigins[1] != "http://localhost:4173" {
		t.Fatalf("CORSAllowedOrigins = %#v", cfg.CORSAllowedOrigins)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
