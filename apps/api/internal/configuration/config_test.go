package configuration

import "testing"

func TestDevHeaderFailsClosedInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db")
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("ENABLE_DEV_IDENTITY_HEADER", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.IsDevOrTest() {
		t.Fatal("production must not be dev/test")
	}
	if cfg.EnableDevIdentityHeader {
		t.Fatal("dev identity header MUST fail closed in production")
	}
	if !cfg.CookieSecure {
		t.Fatal("cookies must default secure in production")
	}
}

func TestMissingSessionSecretRejectedInStaging(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db")
	t.Setenv("SESSION_SECRET", "short")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for short SESSION_SECRET in staging")
	}
}
