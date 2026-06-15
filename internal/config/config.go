package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the nested configuration from YAML
type Config struct {
	App struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"app"`
	DB struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"db"`
}

// Load reads config from configs/config.yaml or environment variables
func Load() *Config {
	viper.SetConfigFile("configs/config.yaml")
	viper.AutomaticEnv()
	// Allow environment variables like APP_PORT to map to app.port
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Failed to read config file: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Fatal error config file: %v", err)
	}

	// Fallback logic if missing
	if cfg.App.Port == "" {
		cfg.App.Port = "8080" // Default port
	}

	return &cfg
}
