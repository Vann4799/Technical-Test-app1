package main

import (
	"log"

	"mahasiswa-management/backend/config"
	_ "mahasiswa-management/backend/docs"
	"mahasiswa-management/backend/middleware"
	"mahasiswa-management/backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title Sistem Manajemen Data Mahasiswa API
// @version 1.0
// @description REST API untuk mengelola data mahasiswa dan jurusan.
// @host localhost:8080
// @BasePath /api
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	if err := config.AutoMigrate(db); err != nil {
		log.Fatalf("failed to run migration: %v", err)
	}

	router := gin.Default()
	router.Use(middleware.CORS())
	routes.Register(router, db)

	port := config.Env("PORT", "8080")
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
