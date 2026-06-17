package repository

import (
	"mall-admin-server/internal/model"

	"gorm.io/gorm"
)

type RoleRepo struct{ DB *gorm.DB }

func (r *RoleRepo) All() ([]model.Role, error) {
	var roles []model.Role
	err := r.DB.Find(&roles).Error
	return roles, err
}

func (r *RoleRepo) FindByID(id uint) (*model.Role, error) {
	var role model.Role
	err := r.DB.First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepo) Create(role *model.Role) error { return r.DB.Create(role).Error }
func (r *RoleRepo) Update(role *model.Role) error { return r.DB.Save(role).Error }
func (r *RoleRepo) Delete(id uint) error           { return r.DB.Delete(&model.Role{}, id).Error }
