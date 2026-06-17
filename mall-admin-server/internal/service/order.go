package service

import (
	"mall-admin-server/internal/repository"
)

type OrderService struct{ Repo *repository.OrderRepo }

func (s *OrderService) List(page, size int, status, keyword string) (interface{}, int64, error) {
	return s.Repo.Page(page, size, status, keyword)
}

func (s *OrderService) GetByID(id uint) (interface{}, error) { return s.Repo.FindByID(id) }

func (s *OrderService) UpdateStatus(id uint, status string) error {
	return s.Repo.UpdateStatus(id, status)
}
