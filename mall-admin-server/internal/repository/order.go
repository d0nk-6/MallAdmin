package repository

import (
	"mall-admin-server/internal/model"

	"gorm.io/gorm"
)

type OrderRepo struct{ DB *gorm.DB }

func (r *OrderRepo) Page(page, size int, status, keyword string) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64
	q := r.DB.Model(&model.Order{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if keyword != "" {
		q = q.Where("order_no LIKE ?", "%"+keyword+"%")
	}
	q.Count(&total)
	err := q.Preload("Items").Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepo) FindByID(id uint) (*model.Order, error) {
	var o model.Order
	err := r.DB.Preload("Items").First(&o, id).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) UpdateStatus(id uint, status string) error {
	return r.DB.Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error
}
