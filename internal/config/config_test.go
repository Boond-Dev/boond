package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadGeneratesAndPersistsSecret(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BOOND_STORAGE_PATH", filepath.Join(dir, "media"))
	t.Setenv("BOOND_JWT_SECRET", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.JWTSecret) < 32 || len(cfg.SealingKey) != 32 {
		t.Fatalf("weak keys: %d/%d", len(cfg.JWTSecret), len(cfg.SealingKey))
	}
	path := filepath.Join(dir, "media", "secrets", "jwt.key")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 && os.PathSeparator != '\\' {
		t.Fatalf("secret file is too permissive: %o", info.Mode().Perm())
	}
	again, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if string(again.JWTSecret) != string(cfg.JWTSecret) {
		t.Fatal("secret changed between loads")
	}
}

func TestLoadRotatesRetiredExampleSecret(t *testing.T) {
	t.Setenv("BOOND_STORAGE_PATH", t.TempDir())
	t.Setenv("BOOND_JWT_SECRET", "cOOMEoQPjwcqelZH6BB6fhbDlAB14vYEYylugw0T-sI")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.JWTSecretRotated || string(cfg.JWTSecret) == "cOOMEoQPjwcqelZH6BB6fhbDlAB14vYEYylugw0T-sI" {
		t.Fatal("retired secret was not replaced")
	}
}

func TestLoadRejectsInvalidBoolean(t *testing.T) {
	t.Setenv("BOOND_STORAGE_PATH", t.TempDir())
	t.Setenv("BOOND_SECURE_COOKIES", "yes")
	if _, err := Load(); err == nil {
		t.Fatal("accepted invalid boolean")
	}
}
