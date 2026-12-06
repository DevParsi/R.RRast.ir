package config

import (
	"log"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port        string `env:"ROORAST_PORT" envDefault:"8080"`
	DBPath      string `env:"ROORAST_DB" envDefault:"data/roorast.an"`
	FilesPath   string `env:"ROORAST_FILES" envDefault:"data/files"`
	Domain      string `env:"ROORAST_DOMAIN" envDefault:"R.RRast.ir"`
	ShortDomain string `env:"ROORAST_SHORT" envDefault:"s.RRast.ir"`
	Salt        string `env:"ROORAST_SALT"`
}

func Load() Config {
	cfg := Config{}
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}
