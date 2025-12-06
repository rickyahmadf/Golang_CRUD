package handler

import (
	"latihan/model"
	"latihan/repository"

	"github.com/gofiber/fiber/v2"
)

func GetAllTickets(c *fiber.Ctx) error {
	tickets, err := repository.GetAllTickets()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal mengambil data ticket",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil semua ticket",
		"data":    tickets,
	})
}

func GetTicketByID(c *fiber.Ctx) error {
	id := c.Params("id")

	ticket, err := repository.GetTicketByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "Ticket tidak ditemukan",
		})
	}

	return c.JSON(ticket)
}

func CreateTicket(c *fiber.Ctx) error {
	var data model.Ticket

	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input tidak valid",
		})
	}

	if data.KodeTiket == "" || data.NamaEvent == "" || data.TanggalEvent == "" {
		return c.Status(400).JSON(fiber.Map{
			"message": "Field string wajib diisi",
		})
	}

	if data.JumlahTiket < 0 {
		return c.Status(400).JSON(fiber.Map{
			"message": "Jumlah tiket tidak boleh negatif",
		})
	}

	err := repository.CreateTicket(data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Gagal menambah ticket",
			"error":   err.Error(),
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Ticket berhasil ditambahkan",
		"data":    data,
	})
}

func UpdateTicket(c *fiber.Ctx) error {
	id := c.Params("id")

	var body model.Ticket
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Input tidak valid",
		})
	}

	updated, err := repository.UpdateTicket(id, body)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "Ticket tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Ticket berhasil diperbarui",
		"data":    updated,
	})
}

func DeleteTicket(c *fiber.Ctx) error {
	id := c.Params("id")

	err := repository.DeleteTicket(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "Ticket tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Ticket berhasil dihapus",
	})
}
