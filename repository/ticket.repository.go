package repository

import (
	"latihan/config"
	"latihan/model"
)

// GET ALL
func GetAllTickets() ([]model.Ticket, error) {
	var tickets []model.Ticket
	err := config.GetDB().Find(&tickets).Error
	return tickets, err
}

// GET BY ID
func GetTicketByID(id string) (model.Ticket, error) {
	var ticket model.Ticket
	err := config.GetDB().First(&ticket, "id = ?", id).Error
	return ticket, err
}

// INSERT
func CreateTicket(ticket model.Ticket) error {
	return config.GetDB().Create(&ticket).Error
}

// UPDATE
func UpdateTicket(id string, data model.Ticket) (model.Ticket, error) {
	var ticket model.Ticket

	err := config.GetDB().First(&ticket, "id = ?", id).Error
	if err != nil {
		return ticket, err
	}

	config.GetDB().Model(&ticket).Updates(data)

	return ticket, nil
}

// DELETE
func DeleteTicket(id string) error {
	return config.GetDB().Delete(&model.Ticket{}, "id = ?", id).Error
}
