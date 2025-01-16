package serives

import "crm/internal/models"

type service struct {
	storage Storage
}

func New(s Storage) *service {
	return &service{
		storage: s,
	}
}

func (s *service) GetUsers() ([]models.Users, error) {
	return s.storage.GetUsers()
}
