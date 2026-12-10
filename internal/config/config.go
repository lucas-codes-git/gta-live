package config

// Load envs once in here, add to Config struct

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port int
}

func Load() (Config, error) {

	value, exists := os.LookupEnv("PORT")
	if exists == false {
		return Config{},
			fmt.Errorf("no value found for port")
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return Config{},
			fmt.Errorf("parsing PORT: %w", err)
	}

	if parsed < 1 || parsed > 65535 {
		return Config{}, fmt.Errorf("PORT must be between 1 and 65535: got %d", parsed)
	}

	return Config{Port: parsed}, nil

}
