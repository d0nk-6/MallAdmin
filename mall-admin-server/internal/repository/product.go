package repository

import (
	"mall-admin-server/internal/model"

	"gorm.io/gorm"
)

type ProductRepo struct{ DB *gorm.DB }

func (r *ProductRepo) Page(page, size int, keyword string, categoryID uint, status *int) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64
	q := r.DB.Model(&model.Product{})
	if keyword != "" {
		q = q.Where("name LIKE ?", "%"+keyword+"%")
	}
	if categoryID > 0 {
		q = q.Where("category_id = ?", categoryID)
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	q.Count(&total)
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&products).Error
	return products, total, err
}

func (r *ProductRepo) FindByID(id uint) (*model.Product, error) {
	var p model.Product
	err := r.DB.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepo) Create(p *model.Product) error { return r.DB.Create(p).Error }
func (r *ProductRepo) Update(p *model.Product) error { return r.DB.Save(p).Error }
func (r *ProductRepo) Delete(id uint) error           { return r.DB.Delete(&model.Product{}, id).Error }
func (r *ProductRepo) UpdateStatus(id uint, status int) error {
	return r.DB.Model(&model.Product{}).Where("id = ?", id).Update("status", status).Error
}

// Category
type CategoryRepo struct{ DB *gorm.DB }

func (r *CategoryRepo) All() ([]model.Category, error) {
	var cats []model.Category
	err := r.DB.Order("sort ASC").Find(&cats).Error
	return cats, err
}

func (r *CategoryRepo) FindByID(id uint) (*model.Category, error) {
	var c model.Category
	err := r.DB.First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepo) Create(c *model.Category) error { return r.DB.Create(c).Error }
func (r *CategoryRepo) Update(c *model.Category) error { return r.DB.Save(c).Error }
func (r *CategoryRepo) Delete(id uint) error           { return r.DB.Delete(&model.Category{}, id).Error }
