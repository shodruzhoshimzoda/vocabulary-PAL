package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)




type Config struct {
	HttpAddr 	string 		`env:"HTTP_ADDR" env-default:":8080"`
	DatabaseURL	string		`env:"DATABASE_URL" env-required:"true"`
	CORSOrigin	string		`env:"CORS_ORIGIN" env-default:"http://localhost:5173"`
	GeminiAPIKey  string `env:"GEMINI_API_KEY"`
	GeminiModel   string `env:"GEMINI_MODEL" env-default:"gemini-3.5-flash"`
	GeminiBaseURL string `env:"GEMINI_BASE_URL" env-default:"https://generativelanguage.googleapis.com/v1beta"`
}


// Loading configuration from .env file
func Load() (*Config, error) {
	_  = godotenv.Load()

	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return &Config{}, fmt.Errorf("rad config %v", err)
	}


	return &cfg, nil

}