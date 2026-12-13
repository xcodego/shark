package sharkapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewOptionWithConfigFile_ReadsDBTLS(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
env: test
id: "2"
db:
  host: 127.0.0.1:4000
  user: root
  password: secret
  database: kgame
  tls: tidb
  max_idle_conns: 10
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	opts, err := NewOptionWithConfigFile("kgame", "game-test", path)
	if err != nil {
		t.Fatalf("NewOptionWithConfigFile: %v", err)
	}
	if opts.db == nil {
		t.Fatal("expected db config")
	}
	if opts.db.Tls != "tidb" {
		t.Fatalf("db.tls = %q, want %q", opts.db.Tls, "tidb")
	}
	if opts.db.Host != "127.0.0.1:4000" {
		t.Fatalf("db.host = %q", opts.db.Host)
	}
	if opts.db.MaxIdleConns != 10 {
		t.Fatalf("db.max_idle_conns = %d, want 10", opts.db.MaxIdleConns)
	}
	if opts.env != "test" || opts.id != "2" {
		t.Fatalf("env/id = %q/%q", opts.env, opts.id)
	}
}

func TestNewOptionWithConfigFile_MissingFile(t *testing.T) {
	_, err := NewOptionWithConfigFile("kgame", "game-test", filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
}
