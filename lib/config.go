package lib

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Log Log `yaml:"log"`
}

type Log struct {
	Level     string `yaml:"level"`
	Outfile   string `yaml:"outfile"`
	Timestamp bool   `yaml:"timestamp"`
}

func Configure() (config Config, err error) {
	content, err := os.ReadFile("config.yml")
	if Check(err, false) {
		return Config{}, err
	}

	config = Config{}
	err2 := yaml.Unmarshal(content, &config)
	if Check(err2, false) {
		return Config{}, err2
	}

	return config, nil
}
