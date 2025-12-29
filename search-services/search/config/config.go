package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	LogLevel     string        `yaml:"log_level" env:"LOG_LEVEL" env-default:"INFO"`
	Address      string        `yaml:"search_address" env:"SEARCH_ADDRESS" env-default:":8080"`
	DBAddress    string        `yaml:"db_address" env:"DB_ADDRESS"`
	WordsAddress string        `yaml:"words_address" env:"WORDS_ADDRESS"`
	BrokerAddress string       `yaml:"broker_address" env:"BROKER_ADDRESS"`
	IndexTTL     time.Duration `yaml:"index_ttl" env:"INDEX_TTL" env-default:"20s"`
	DefaultLimit int           `yaml:"default_limit" env:"SEARCH_DEFAULT_LIMIT" env-default:"10"`
	MaxLimit     int           `yaml:"max_limit" env:"SEARCH_MAX_LIMIT" env-default:"50"`
}

func (c Config) validate() error {
	switch {
	case c.Address == "":
		return fmt.Errorf("search address must be set")
	case c.DBAddress == "":
		return fmt.Errorf("db address must be set")
	case c.WordsAddress == "":
		return fmt.Errorf("words address must be set")
	case c.DefaultLimit <= 0:
		return fmt.Errorf("default limit must be positive")
	case c.MaxLimit > 0 && c.DefaultLimit > c.MaxLimit:
		return fmt.Errorf("default limit cannot exceed max limit")
	case c.IndexTTL <= 0:
		return fmt.Errorf("index TTL must be positive")
	default:
		return nil
	}
}

func Load() (Config, error) {
	var path string
	flag.StringVar(&path, "config", "", "path to config file")
	flag.Parse()

	var cfg Config
	if path != "" {
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	} else {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			return Config{}, fmt.Errorf("read env: %w", err)
		}
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

