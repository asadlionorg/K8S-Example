package main

import (
	"log"
	"time"

	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/app"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	app.App(r)

	addr := ":8081"
	log.Printf("🚀 Server started ✅ at http://localhost%s | %s\n", addr, time.Now().Format(time.RFC1123))

	if err := r.Run(addr); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}