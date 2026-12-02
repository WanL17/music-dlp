package config

import (
	"fmt"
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
	fmt.Println("Environment variables found.")
	return nil
}