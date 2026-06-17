package repository

import (
	"mall-admin-server/internal/model"

	"gorm.io/gorm"
)

type UserRepo struct{ DB *gorm.DB }

func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.DB.Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByID(id uint) (*model.User, error) {
	var u model.User
	err := r.DB.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Page(page, size int, keyword string) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	q := r.DB.Model(&model.User{})
	if keyword != "" {
		q = q.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	q.Count(&total)
	err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&users).Error
	return users, total, err
}

func (r *UserRepo) Create(u *model.User) error { return r.DB.Create(u).Error }
func (r *UserRepo) Update(u *model.User) error { return r.DB.Save(u).Error }
func (r *UserRepo) UpdateStatus(id uint, status int) error {
	return r.DB.Model(&model.User{}).Where("id = ?", id).Update("status", status).Error
}
