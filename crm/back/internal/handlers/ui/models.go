package ui

import "crm/internal/models"

type Services interface {
	GetUsers() ([]models.Users, error)
}
