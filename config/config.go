package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yaml/go-yaml"
)

type Config struct {
	Name     string         `yaml:"name"`
	Port     int            `yaml:"port"`
	Debug    bool           `yaml:"debug"`
	Database DatabaseConfig `yaml:"database"`
	Cache    struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"cache"`
	LogPretty   bool     `yaml:"log_pretty"`
	LogLevels   []string `yaml:"log_levels"`
	DisableAuth bool     `yaml:"disable_auth"`
}

func LoadDefault() (Config, error) {
	path := os.Getenv(EnvConfigPath)
	if path != "" {
		return Load(path)
	}

	path, err := UserConfigPath()
	if err != nil {
		return Config{}, fmt.Errorf("load config: set %s or provide a user config path: %w", EnvConfigPath, err)
	}

	return Load(path)
}

func UserConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "simpleforge", "config.yaml"), nil
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	SslMode  string `yaml:"sslmode"`
}

func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config file: %w", err)
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return cfg, fmt.Errorf("decode yaml: %w", err)
	}

	return cfg, nil
}
