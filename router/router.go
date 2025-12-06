package router

import (
	"latihan/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/tickets", handler.GetAllTickets)
	api.Get("/tickets/:id", handler.GetTicketByID)
	api.Post("/tickets", handler.CreateTicket)
	api.Put("/tickets/:id", handler.UpdateTicket)
	api.Delete("/tickets/:id", handler.DeleteTicket)
}
