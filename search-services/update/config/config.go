package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type XKCD struct {
	URL         string        `yaml:"url" env:"XKCD_URL"`
	Concurrency int           `yaml:"concurrency" env:"XKCD_CONCURRENCY"`
	Timeout     time.Duration `yaml:"timeout" env:"XKCD_TIMEOUT"`
	CheckPeriod time.Duration `yaml:"check_period" env:"XKCD_CHECK_PERIOD"`
}

func (x *XKCD) validate() error {
	if x.URL == "" {
		return fmt.Errorf("xkcd URL must be set")
	}

	if x.Concurrency <= 0 {
		return fmt.Errorf("xkcd concurrency must be positive")
	}

	if x.Timeout <= 0 {
		return fmt.Errorf("xkcd timeout must be positive")
	}

	if x.CheckPeriod <= 0 {
		return fmt.Errorf("xkcd check period must be positive")
	}

	return nil
}

type UpdateServer struct {
	LogLevel     string `yaml:"log_level" env:"LOG_LEVEL"`
	Address      string `yaml:"update_address" env:"UPDATE_ADDRESS"`
	XKCD         XKCD   `yaml:"xkcd"`
	DBAddress    string `yaml:"db_address" env:"DB_ADDRESS"`
	WordsAddress string `yaml:"words_address" env:"WORDS_ADDRESS"`
	BrokerAddress string `yaml:"broker_address" env:"BROKER_ADDRESS"`
}

func (u *UpdateServer) validate() error {
	if u.Address == "" {
		return fmt.Errorf("update address must be set")
	}

	if u.DBAddress == "" {
		return fmt.Errorf("db address must be set")
	}

	if u.WordsAddress == "" {
		return fmt.Errorf("words address must be set")
	}

	if err := u.XKCD.validate(); err != nil {
		return fmt.Errorf("invalid xkcd config: %s", err.Error())
	}

	return nil
}

type Config struct {
	UpdateServer UpdateServer `yaml:"update_server"`
}

func LoadConfig() (*Config, error) {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	cfg := &Config{}

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to read config file: %s", err.Error())
		}
	} else {
		if err := cleanenv.ReadEnv(cfg); err != nil {
			return nil, fmt.Errorf("failed to read environment variables: %s", err.Error())
		}
	}

	if err := cfg.UpdateServer.validate(); err != nil {
		return nil, fmt.Errorf("invalid update server config: %s", err.Error())
	}

	return cfg, nil
}
