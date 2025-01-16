package handlers

import "crm/internal/models"

type Services interface {
	GetUsers() ([]models.Users, error)
}
