package service

import (
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/repository"
)

type ProductService struct {
	ProductRepo  *repository.ProductRepo
	CategoryRepo *repository.CategoryRepo
}

func (s *ProductService) List(page, size int, keyword string, categoryID uint, status *int) ([]model.Product, int64, error) {
	return s.ProductRepo.Page(page, size, keyword, categoryID, status)
}

func (s *ProductService) GetByID(id uint) (*model.Product, error) { return s.ProductRepo.FindByID(id) }
func (s *ProductService) Create(p *model.Product) error           { return s.ProductRepo.Create(p) }
func (s *ProductService) Update(p *model.Product) error           { return s.ProductRepo.Update(p) }
func (s *ProductService) Delete(id uint) error                    { return s.ProductRepo.Delete(id) }
func (s *ProductService) UpdateStatus(id uint, status int) error {
	return s.ProductRepo.UpdateStatus(id, status)
}

func (s *ProductService) Categories() ([]model.Category, error) {
	return s.CategoryRepo.All()
}

func (s *ProductService) CreateCategory(c *model.Category) error {
	return s.CategoryRepo.Create(c)
}

func (s *ProductService) UpdateCategory(c *model.Category) error {
	return s.CategoryRepo.Update(c)
}

func (s *ProductService) DeleteCategory(id uint) error {
	return s.CategoryRepo.Delete(id)
}
