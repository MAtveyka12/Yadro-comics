package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPConfig struct {
	Address string        `yaml:"address" env:"API_ADDRESS" env-default:":8080"`
	Timeout time.Duration `yaml:"timeout" env:"API_TIMEOUT" env-default:"10m"`
}

type Config struct {
	LogLevel          string        `yaml:"log_level" env:"LOG_LEVEL" env-default:"INFO"`
	SearchConcurrency int           `yaml:"search_concurrency" env:"SEARCH_CONCURRENCY" env-default:"10"`
	SearchRate        int           `yaml:"search_rate" env:"SEARCH_RATE" env-default:"100"`
	HTTPConfig        HTTPConfig    `yaml:"api_server"`
	WordsAddress      string        `yaml:"words_address" env:"WORDS_ADDRESS" env-default:"words:8080"`
	UpdateAddress     string        `yaml:"update_address" env:"UPDATE_ADDRESS" env-default:"update:8080"`
	SearchAddress     string        `yaml:"search_address" env:"SEARCH_ADDRESS" env-default:"search:8080"`
	TokenTTL          time.Duration `yaml:"token_ttl" env:"TOKEN_TTL" env-default:"2m"`
	AdminUser         string        `yaml:"admin_user" env:"ADMIN_USER" env-default:"admin"`
	AdminPassword     string        `yaml:"admin_password" env:"ADMIN_PASSWORD" env-default:"password"`
}

func LoadConfig() (*Config, error) {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	cfg := &Config{}

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		return nil, fmt.Errorf("failed to read environment variables: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.HTTPConfig.Address == "" {
		return fmt.Errorf("api address must be set")
	}

	if c.WordsAddress == "" {
		return fmt.Errorf("words address must be set")
	}

	if c.UpdateAddress == "" {
		return fmt.Errorf("update address must be set")
	}

	if c.SearchAddress == "" {
		return fmt.Errorf("search address must be set")
	}

	if c.SearchConcurrency <= 0 {
		return fmt.Errorf("search concurrency must be positive")
	}

	if c.SearchRate <= 0 {
		return fmt.Errorf("search rate must be positive")
	}

	if c.TokenTTL <= 0 {
		return fmt.Errorf("token TTL must be positive")
	}

	return nil
}
