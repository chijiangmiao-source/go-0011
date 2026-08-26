package config

import (
	"encoding/json"
	"fmt"
	"os"
)

func Load(path string) (ConfigSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ConfigSet{}, fmt.Errorf("read config: %w", err)
	}
	var cfg ConfigSet
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ConfigSet{}, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return ConfigSet{}, err
	}
	return cfg, nil
}
