package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"task-management/config"
	"task-management/internal/middleware"
	"task-management/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("file .env tidak ditemukan, pakai environment sistem")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET belum diisi di .env")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("gagal konek database: ", err)
	}
	defer db.Close()
	log.Println("database terhubung")

	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	routes.Setup(r, db, jwtSecret)

	r.Run("127.0.0.1:8080")
}
