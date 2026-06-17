package service

import (
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct{ Repo *repository.UserRepo }

func (s *UserService) List(page, size int, keyword string) ([]model.User, int64, error) {
	return s.Repo.Page(page, size, keyword)
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	return s.Repo.FindByID(id)
}

func (s *UserService) Create(u *model.User) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	u.Password = string(hash)
	return s.Repo.Create(u)
}

func (s *UserService) Update(u *model.User) error {
	if u.Password != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		u.Password = string(hash)
	}
	return s.Repo.Update(u)
}

func (s *UserService) UpdateStatus(id uint, status int) error {
	return s.Repo.UpdateStatus(id, status)
}
