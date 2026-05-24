package config

import (
	"fmt"
	"os"

	"github.com/yaml/go-yaml"
)

type Config struct {
	Name     string `yaml:"name"`
	Port     int    `yaml:"port"`
	Debug    bool   `yaml:"debug"`
	Database struct {
		Host     string `yaml:"Host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"database"`
	Cache struct {
		Host string `yaml:"Host"`
		Port int    `yaml:"port"`
	} `yaml:"cache"`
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
