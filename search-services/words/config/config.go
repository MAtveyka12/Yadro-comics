package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type WordsServer struct {
	Port            int           `yaml:"port" env:"WORDS_GRPC_PORT"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"WORDS_READ_TIMEOUT"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"WORDS_WRITE_TIMEOUT"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"WORDS_SHUTDOWN_TIMEOUT"`
	IdleTimeout     time.Duration `yaml:"idle_timeout" env:"WORDS_IDLE_TIMEOUT"`
	MaxMessageSize  int           `yaml:"max_message_size" env:"WORDS_MAX_MESSAGE_SIZE"`
}

func (w *WordsServer) Address() string {
	return fmt.Sprintf(":%d", w.Port)
}

func (w *WordsServer) validate() error {
	switch {
	case w.Port <= 0 || w.Port > 65535:
		return fmt.Errorf("invalid port: %d", w.Port)
	case w.ReadTimeout <= 0:
		return fmt.Errorf("read timeout must be positive")
	case w.WriteTimeout <= 0:
		return fmt.Errorf("write timeout must be positive")
	case w.ShutdownTimeout <= 0:
		return fmt.Errorf("shutdown timeout must be positive")
	case w.IdleTimeout <= 0:
		return fmt.Errorf("idle timeout must be positive")
	case w.MaxMessageSize <= 0:
		return fmt.Errorf("max message size must be positive")
	default:
		return nil
	}
}

type Config struct {
	WordsServer WordsServer `yaml:"words_server"`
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

	if err := cfg.WordsServer.validate(); err != nil {
		return nil, fmt.Errorf("invalid words server config: %s", err.Error())
	}

	return cfg, nil
}

