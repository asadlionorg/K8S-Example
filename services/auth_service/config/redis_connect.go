package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func LoadEnv() {
    envPaths := []string{
		"/app/.env",
        "../../.env",
        "../.env",
        "../../../.env",
    }
    
    loaded := false
    for _, path := range envPaths {
        if _, err := os.Stat(path); err == nil {
            if err := godotenv.Load(path); err == nil {
                log.Printf("✅ .env loaded from: %s", path)
                loaded = true
                break
            }
        }
    }
    
    if !loaded {
        log.Printf("⚠️ No .env file found, using environment variables")
    }
    
    // Отладочная информация
    log.Printf("REDIS_DB: %s", os.Getenv("REDIS_DB"))
}

var Ctx = context.Background()

func ConnectToRedis() (*redis.Client, error) {
    // Загружаем .env
    LoadEnv()
    
    redisHost := os.Getenv("REDIS_HOST")
    redisPort := os.Getenv("REDIS_PORT")
    redisPassword := os.Getenv("REDIS_PASSWORD")
    redisDBStr := os.Getenv("REDIS_DB")
    
    // Проверяем, что переменные не пустые
    if redisHost == "" || redisPort == "" || redisDBStr == "" {
        return nil, fmt.Errorf("redis configuration is incomplete")
    }
    
    redisDB, err := strconv.Atoi(redisDBStr)
    if err != nil {
        return nil, fmt.Errorf("invalid REDIS_DB value: %s", redisDBStr)
    }
    
    client := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
        Password: redisPassword,
        DB:       redisDB,
    })
    
    // Проверяем подключение
    _, err = client.Ping(Ctx).Result()
    if err != nil {
        return nil, err
    }
    log.Printf("Успешное подключение к Redis: %v", client)
    return client, nil
}
