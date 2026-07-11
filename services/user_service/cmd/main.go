package main

import (
	"log"

	"github.com/asadlionorg/K8S-Example/services/user_service/internal/app"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Инициализация приложения (БД, Redis, Роуты, gRPC)
	app.App(r)

	// Запуск сервера
	addr := ":8080"
	log.Printf("🚀 User Service started on http://localhost%s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("🚨 Ошибка запуска сервера: %v", err)
	}
}
