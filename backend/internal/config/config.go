// Package config reads the settings from the environment.
package config

import (
	"errors"
	"os"
)

type Config struct {
	Port         string
	DatabaseURL  string
	SetupCode    string
	SecureCookie bool
}

func Load() (Config, error) {
	c := Config{
		Port:         os.Getenv("PORT"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		SetupCode:    os.Getenv("SETUP_CODE"),
		SecureCookie: os.Getenv("INSECURE_COOKIE") != "true",
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is not set")
	}
	if len(c.SetupCode) < 24 {
		return c, errors.New("SETUP_CODE must be a random value of at least 24 characters")
	}
	return c, nil
}
