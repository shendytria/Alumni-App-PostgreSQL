package config

import (
	"alumni-app/app/repository"
	"alumni-app/app/service"
	"alumni-app/route"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func NewApp() *fiber.App {
	// Inisialisasi Fiber dengan custom error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Tambahin middleware logger
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// Init repositories
	alumniRepo := repository.NewAlumniRepository()
	pekerjaanRepo := repository.NewPekerjaanRepository()
	userRepo := repository.NewUserRepository()

	// Init services
	alumniService := service.NewAlumniService(alumniRepo)
	pekerjaanService := service.NewPekerjaanService(pekerjaanRepo)
	userService := service.NewUserService(userRepo)

	// Register routes
	route.RegisterRoutes(app, alumniService, pekerjaanService, userService)

	return app
}

func StartServer(app *fiber.App, port string) {
	log.Fatal(app.Listen(":" + port))
}
