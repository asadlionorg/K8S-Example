package app

import (
	"log"
	"time"

	"github.com/asadlionorg/K8S-Example/services/user_service/config"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/api"
	grpc "github.com/asadlionorg/K8S-Example/services/user_service/internal/gRPC"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/repositories"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/routes"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/services"
	"github.com/gin-gonic/gin"
)

func App(r *gin.Engine) {
	// Конфиг
    config.LoadEnv()

	r.GET("/health", func(c *gin.Context) {
    	c.JSON(200, gin.H{"status": "ok"})
	})

	// Подключаем Postgres
	db, err := config.ConnectToDB()
	log.Println("✅ Postgres подключен")
	if err != nil {
		log.Printf("⚠ Ошибка подключения к Postgres: %v. Попытка переподключения...", err)
		time.Sleep(3 * time.Second)
		db, err = config.ConnectToDB()
		if err != nil {
			log.Fatal("🚨 Не удалось подключиться к Postgres после повторной попытки")
		}
	}

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)

	// Запуск gRPC сервера в отдельной горутине
	go func() {
		if err := grpc.StartGRPCServer(userService, "50051"); err != nil {
			log.Fatalf("gRPC failed: %v", err)
		}
	}()

	userApi := api.NewUserApi(userService)

	routes.RegisterAllRoutes(r, userApi)
	log.Println("✅ User Service инициализирован.")
}
