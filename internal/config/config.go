package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Floors   int
	Monsters int
	OpenAt   string
	Duration int
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
