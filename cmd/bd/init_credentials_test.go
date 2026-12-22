package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/steveyegge/beads/internal/storage/dolt"
)

func setInitCredentials(t *testing.T) {
	t.Helper()
	isolateBeadsDirForTest(t)
	t.Setenv("BEADS_DOLT_PASSWORD", "")
	credentials := filepath.Join(t.TempDir(), "credentials")
	if err := os.WriteFile(credentials, []byte("[db.example.com:3307]\npassword=file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BEADS_CREDENTIALS_FILE", credentials)
}

func TestInitStorePasswordFromServerFlags(t *testing.T) {
	setInitCredentials(t)

	// --server-port 3307 is applied before the lookup; the pre-flag port is 0.
	cfg := &dolt.Config{ServerPort: 0}
	applyInitServerOverrides(cfg, "db.example.com", "db.example.com", 3307, "", "")
	if cfg.ServerPassword != "file-secret" {
		t.Errorf("password = %q, want credentials-file entry", cfg.ServerPassword)
	}

	// Host init dials comes from initHost even when --server-host is unset.
	cfg = &dolt.Config{}
	applyInitServerOverrides(cfg, "db.example.com", "", 3307, "", "")
	if cfg.ServerPassword != "file-secret" {
		t.Errorf("password with empty --server-host = %q, want credentials-file entry", cfg.ServerPassword)
	}

	// A different endpoint gets nothing.
	cfg = &dolt.Config{}
	applyInitServerOverrides(cfg, "db.example.com", "db.example.com", 3308, "", "")
	if cfg.ServerPassword != "" {
		t.Errorf("other port password = %q, want empty", cfg.ServerPassword)
	}
	cfg = &dolt.Config{}
	applyInitServerOverrides(cfg, "other.example.com", "other.example.com", 3307, "", "")
	if cfg.ServerPassword != "" {
		t.Errorf("other host password = %q, want empty", cfg.ServerPassword)
	}
}

func TestInitStorePasswordKeepsExistingAndEnvWins(t *testing.T) {
	setInitCredentials(t)

	cfg := &dolt.Config{ServerPassword: "preset"}
	applyInitServerOverrides(cfg, "db.example.com", "db.example.com", 3307, "", "")
	if cfg.ServerPassword != "preset" {
		t.Errorf("preset password = %q, want kept", cfg.ServerPassword)
	}

	t.Setenv("BEADS_DOLT_PASSWORD", "env-secret")
	cfg = &dolt.Config{}
	applyInitServerOverrides(cfg, "db.example.com", "db.example.com", 3307, "", "")
	if cfg.ServerPassword != "env-secret" {
		t.Errorf("env override password = %q, want env value", cfg.ServerPassword)
	}
}
