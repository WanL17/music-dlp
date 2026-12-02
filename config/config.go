package config

import (
	"os"
	"github.com/joho/godotenv"
)

type EnvConfig struct {
	ApiKey 	 string `json:"api_key"`
}

func GetEnvVariables(config *EnvConfig) error {
	var err error = godotenv.Load(".env")
	if err != nil {
		return err
	}
	config.ApiKey = os.Getenv("GOOGLE_API_KEY")
	return nil
}