package config

import (
	"os"
)

type Config struct {
	DBUrl      string
	JwtSecret  string
	ServerPort string
}

func LoadConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // default fixed port
	}

	return Config{
		DBUrl:      os.Getenv("DB_URL"),
		JwtSecret:  os.Getenv("JWT_SECRET"),
		ServerPort: port,
	}
}
