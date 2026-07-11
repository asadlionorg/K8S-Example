package app

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/asadlionorg/K8S-Example/services/auth_service/config"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/api"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/clients"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/repositories"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/routes"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/services"
)

func App(r *gin.Engine) {
	config.LoadEnv()

	r.GET("/health", func(c *gin.Context) {
    	c.JSON(200, gin.H{"status": "ok"})
	})

	// Подключаемся к Redis
	redisClient, err := config.ConnectToRedis()
	if err != nil {
		log.Printf("⚠ Ошибка подключения к Redis: %v. Попытка переподключения...", err)
		time.Sleep(3 * time.Second)
		redisClient, err = config.ConnectToRedis() // Повторная попытка
		if err != nil {
			log.Fatal("🚨 Не удалось подключиться к Redis после повторной попытки")
		}
	}

	// Clients
	userServiceUrl := os.Getenv("USER_SERVICE_GRPC_HOST")
	if userServiceUrl == "" {
		userServiceUrl = "localhost:50051"
	}
	userClient, err := clients.NewUserClient(
		userServiceUrl,
	)
	if err != nil {
		log.Fatalf("🚨 User service connection failed: %v", err)
	}

	// Репозитории
	tokenRepo := repositories.NewTokenRepository(redisClient)
	blackListTokenRepo := repositories.NewBlackListTokenRepository(redisClient)

	// Services
	userServices := services.NewAuthService(
		tokenRepo, 
		blackListTokenRepo, 
		userClient, 
		redisClient,
	)

    // Api
	userApi := api.NewAuthApi(userServices)

    // Регистрируем роуты
	routes.RegisterAllRoutes(r, userApi)
	
	log.Println("✅ Auth Service инициализирован.")
}
