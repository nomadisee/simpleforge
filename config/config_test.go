package config

import (
	"os"
	"path/filepath"
	"testing"
)

const testConfigYAML = `name: test-simpleforge
port: 8080
debug: true
database:
  host: localhost
  port: 5432
  user: simpleforge
  password: simpleforge
  name: simpleforge
  sslmode: disable
log_pretty: true
log_levels:
  - info
  - error
`

func TestLoadDefaultUsesSimpleForgeConfigEnvVar(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "custom.yaml")
	writeTestConfig(t, path, testConfigYAML)

	t.Setenv(EnvConfigPath, path)

	cfg, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault() error = %v", err)
	}

	if cfg.Name != "test-simpleforge" {
		t.Fatalf("Name = %q, want %q", cfg.Name, "test-simpleforge")
	}
}

func TestLoadDefaultFallsBackToUserConfigDir(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "simpleforge", "config.yaml")
	writeTestConfig(t, path, testConfigYAML)

	t.Setenv(EnvConfigPath, "")
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfg, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault() error = %v", err)
	}

	if cfg.Name != "test-simpleforge" {
		t.Fatalf("Name = %q, want %q", cfg.Name, "test-simpleforge")
	}
}

func TestUserConfigPath(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	path, err := UserConfigPath()
	if err != nil {
		t.Fatalf("UserConfigPath() error = %v", err)
	}

	want := filepath.Join(tmp, "simpleforge", "config.yaml")
	if path != want {
		t.Fatalf("UserConfigPath() = %q, want %q", path, want)
	}
}

func writeTestConfig(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
