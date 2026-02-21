package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	MongoURI        string
	DBName          string
	JWTSecret       string
	JWTExpiresHours int
	TMDBAPIKey      string
	TMDBBaseURL     string
	CacheTTLHours   int
}

var AppConfig *Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	AppConfig = &Config{
		Port:            getEnv("PORT", "3000"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://localhost:27017/movieapi"),
		DBName:          getEnv("DB_NAME", "movieapi"),
		JWTSecret:       getEnv("JWT_SECRET", "changeme"),
		JWTExpiresHours: getEnvInt("JWT_EXPIRES_HOURS", 168),
		TMDBAPIKey:      getEnv("TMDB_API_KEY", ""),
		TMDBBaseURL:     getEnv("TMDB_BASE_URL", "https://api.themoviedb.org/3"),
		CacheTTLHours:   getEnvInt("CACHE_TTL_HOURS", 24),
	}

	if AppConfig.TMDBAPIKey == "" {
		log.Println("WARNING: TMDB_API_KEY is not set. Movie search and details won't work.")
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
