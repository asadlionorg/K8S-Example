package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/asadlionorg/K8S-Example/services/user_service/internal/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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
    log.Printf("POSTGRES_USER: %s", os.Getenv("POSTGRES_USER"))
}

func ConnectToDB() (*gorm.DB, error) {
    LoadEnv()
	
	db_name := "userdb"
    db_user := os.Getenv("POSTGRES_USER")
    db_password := os.Getenv("POSTGRES_PASSWORD")
    db_host := os.Getenv("POSTGRES_HOST")
    db_port := os.Getenv("POSTGRES_PORT")
    sslMode := "disable"

    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
        db_host, db_user, db_password, db_name, db_port, sslMode,
    )

	var db *gorm.DB
    var err error

	for i := 0; i < 3; i++ {
		log.Printf("Подключение к базе данных (попытка %d)...", i)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		
		if err == nil {
            log.Println("✅ Успешно подключено к базе данных")
            break
        }

		log.Printf("❌ Ошибка подключения: %v", err)
        time.Sleep(3 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к базе после 3 попыток: %w", err)
	}

	if err := RegisterModels(db); err != nil {
		return nil, fmt.Errorf("ошибка миграции моделей: %w", err)
	}

	return db, nil
}

func RegisterModels(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
	)
	if err != nil {
		log.Printf("Ошибка миграции моделей: %v", err)
		return err
	}
    log.Println("Миграция моделей завершена успешно")
	return nil
}
