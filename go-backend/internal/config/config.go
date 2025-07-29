package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// db config
	DBUser     string
	DBPassword string
	DBPort     string
	DBHost     string
	DBName     string

	// redis config
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int

	// meilisearch config
	SearchEnabled string
	SearchHost    string
	SearchPort    string
	SearchAPIKey  string
	SearchIndex   string

	// Logger configuration
	LogLevel       string
	LogFile        string
	LogDevelopment string

	AdminUserName string
	AdminPassword string
	JWTSecret     string
}

func GetConfig() (*Config, error) {

	err := godotenv.Load()
	if err != nil {
		// 避免使用logger，因为此时logger可能还未初始化
		fmt.Println("No .env file found, using default values or environment variables")
	}

	cfg := &Config{
		DBUser:     getEnv("DB_USER"),
		DBPassword: getEnv("DB_PASSWORD"),
		DBHost:     getEnv("DB_HOST"),
		DBPort:     getEnv("DB_PORT"),
		DBName:     getEnv("DB_NAME"),

		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD"),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		SearchEnabled: getEnv("SEARCH_ENABLED", "false"),
		SearchHost:    getEnv("SEARCH_HOST"),
		SearchPort:    getEnv("SEARCH_PORT"),
		SearchAPIKey:  getEnv("SEARCH_API_KEY"),
		SearchIndex:   getEnv("SEARCH_INDEX"),

		LogLevel:       getEnv("LOG_LEVEL", "info"),
		LogFile:        getEnv("LOG_FILE", ""), // 默认输出到控制台
		LogDevelopment: getEnv("LOG_DEVELOPMENT", "true"),

		AdminUserName: getEnv("ADMIN_USER_NAME"),
		AdminPassword: getEnv("ADMIN_PASSWORD"),
		JWTSecret:     getEnv("JWT_SECRET"),
	}
	return cfg, nil

}

// GetDSN builds and returns the database connection string
func (c *Config) GetDSN() string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
	return dsn
}

// GetRedisAddr returns the Redis connection address
func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

func getEnv(key string, fallback ...string) string {
	value := os.Getenv(key)
	if value == "" && len(fallback) > 0 && fallback[0] != "" {
		return fallback[0]
	}
	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return intValue
}
