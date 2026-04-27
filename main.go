package main

import (
	"PDR/config"
	"PDR/routes"
	"PDR/handlers"
	"PDR/services"
	"PDR/repositories"
	"os"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := config.ConnectDatabase()
	if err != nil {
		panic("Gagal koneksi ke database: " + err.Error())
	}
	// 🔥 INIT DEPENDENCY
	userRepo := &repositories.UserRepository{DB: db}
	authService := &services.AuthService{UserRepo: userRepo}
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()
	r.Use(cors.Default())

	// ✅ sekarang tidak error
	routes.SetupRoutes(r, db, authHandler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server berjalan di port %s\n", port)
	r.Run(":" + port)
}