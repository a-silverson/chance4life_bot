package serives

import "crm/internal/models"

type Storage interface {
	GetUsers() ([]models.Users, error)
}
