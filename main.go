package main

import (
	"latihan/config"
	"latihan/model"
	"latihan/router"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	app := fiber.New()
	// Inisialisasi koneksi ke DB
	config.InitDB()
	// Auto migrate tabel
	config.DB.AutoMigrate(&model.Ticket{})
	// Logging request

	app.Use(logger.New())
	router.SetupRoutes(app)
	app.Listen(":3000")
}
