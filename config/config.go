package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DBUser     string `json:"db_user"`
	DBPass     string `json:"db_pass"`
	DBHost     string `json:"db_host"`
	DBPort     string `json:"db_port"`
	DBName     string `json:"db_name"`
	ReportPath string `json:"report_path"`
}

func LoadConfig() (*Config, error) {
	file, err := os.ReadFile("config.json")
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = json.Unmarshal(file, &cfg)
	return &cfg, err
}
