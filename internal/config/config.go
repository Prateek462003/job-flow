package config

import (
	"strconv"

	"github.com/Prateek462003/job-flow/internal/utils"
	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret     string
	JWTExpireHour int

	ServerPort string

	UploadPath  string
	MaxFileSize int64

	RedisHost string
	RedisPort string
}

var AppConfig *Config

func LoadConfig() error {
	err := godotenv.Load()
	if err != nil {
		return err
	}

	maxfileSize, _ := strconv.ParseInt(utils.GetEnv("MAX_FILE_SIZE", "5242880"), 10, 64)
	jwtExpipreHour, _ := strconv.Atoi(utils.GetEnv("JWT_EXPIRE_HOUR", "24"))

	AppConfig = &Config{
		DBHost:        utils.GetEnv("DB_HOST", "localhost"),
		DBPort:        utils.GetEnv("DB_PORT", "5432"),
		DBUser:        utils.GetEnv("DB_USER", "jobflow_user"),
		DBPassword:    utils.GetEnv("DB_PASSWORD", "jobflow_password"),
		DBName:        utils.GetEnv("DB_NAME", "jobflow_db"),
		JWTSecret:     utils.GetEnv("JWT_SECRET", "default-secret-key"),
		JWTExpireHour: jwtExpipreHour,
		ServerPort:    utils.GetEnv("SERVER_PORT", "8080"),
		UploadPath:    utils.GetEnv("UPLOAD_PATH", "./uploads/resumes"),
		MaxFileSize:   maxfileSize,
		RedisHost:     utils.GetEnv("REDIS_HOST", "localhost"),
		RedisPort:     utils.GetEnv("REDIS_PORT", "6379"),
	}
	return nil
}