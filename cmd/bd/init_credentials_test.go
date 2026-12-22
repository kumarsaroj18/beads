package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitStorePasswordReadsCredentialsFile(t *testing.T) {
	isolateBeadsDirForTest(t)
	t.Setenv("BEADS_DOLT_PASSWORD", "")
	credentials := filepath.Join(t.TempDir(), "credentials")
	if err := os.WriteFile(credentials, []byte("[db.example.com:3307]\npassword=file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BEADS_CREDENTIALS_FILE", credentials)

	if got := initStorePassword("db.example.com", 3307); got != "file-secret" {
		t.Errorf("matching host:port password = %q, want %q", got, "file-secret")
	}
	if got := initStorePassword("db.example.com", 3308); got != "" {
		t.Errorf("other port password = %q, want empty", got)
	}
	if got := initStorePassword("other.example.com", 3307); got != "" {
		t.Errorf("other host password = %q, want empty", got)
	}

	t.Setenv("BEADS_DOLT_PASSWORD", "env-secret")
	if got := initStorePassword("db.example.com", 3307); got != "env-secret" {
		t.Errorf("env override password = %q, want %q", got, "env-secret")
	}
}
