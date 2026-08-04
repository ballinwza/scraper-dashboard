package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config เก็บค่าการตั้งค่าทั้งหมดของแอปพลิเคชัน
type Config struct {
	ServerPort          string `mapstructure:"PORT"`
	Environment         string `mapstructure:"ENV"`
	MongoURI            string `mapstructure:"MONGO_URI"`
	MongoDBName         string `mapstructure:"MONGO_DB_NAME"`
	RedisAddr           string `mapstructure:"REDIS_ADDR"`
	RedisPassword       string `mapstructure:"REDIS_PASSWORD"`
	JWTSecret           string `mapstructure:"JWT_SECRET"`
	JWTExpirationHours 	int    `mapstructure:"JWT_EXPIRATION_HOURS"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("JWT_EXPIRATION_HOURS", 24)

	// อ่านค่าจาก Environment Variables ของ OS ถ้ามี (ไว้ใช้ตอน Deploy บน Cloud เช่น Docker/Render)
	viper.AutomaticEnv()

	if err = viper.ReadInConfig(); err != nil {
		log.Printf("⚠️ Warning: .env file not found, fallback to system environment variables: %v", err)
	}

	err = viper.Unmarshal(&config)
	if err != nil {
		log.Fatalf("❌ Unable to decode configuration into struct: %v", err)
		return
	}

	return config, nil
}