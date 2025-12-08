package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"time"
)

type Config struct {
	Env        string `yaml:"env" env-default:"development"`
	Postgres   `yaml:"postgres"`
	HTTPServer `yaml:"http_server"`
}

type Postgres struct {
	Url string `env-required:"true" env:"HTTP_HOST"`
}

type HTTPServer struct {
	Host        string        `env-required:"true" env:"HTTP_HOST"`
	Port        string        `env-required:"true" env:"HTTP_PORT"`
	Timeout     time.Duration `yaml:"timeout" env-default:"5s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

func MustLoad() *Config {
	var cfg Config

	err := cleanenv.ReadConfig("./config/config.yml", &cfg)
	if err != nil {
		log.Fatalf("config error: %w", err)
	}

	return &cfg
}
