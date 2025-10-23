package main

import (
	"alumni-app/app/repository"
	"alumni-app/app/service"
	"alumni-app/config"
	"alumni-app/database"
	"alumni-app/route"
)

func main() {
	// Load .env
	config.LoadEnv()

	// Init DB
	database.ConnectDB()
	defer database.DB.Close()

	// Init Logger
	config.InitLogger()

	// Init Fiber App
	app := config.NewApp()

	// Init repositories
	userRepo := repository.NewUserRepository()
	alumniRepo := repository.NewAlumniRepository()
	pekerjaanRepo := repository.NewPekerjaanRepository()

	// Init services
	userService := service.NewUserService(userRepo)
	alumniService := service.NewAlumniService(alumniRepo)
	pekerjaanService := service.NewPekerjaanService(pekerjaanRepo)

	// Register routes
	route.RegisterRoutes(app, alumniService, pekerjaanService, userService)

	// Start Server
	port := config.GetEnv("PORT", "3000")
	config.StartServer(app, port)
}
