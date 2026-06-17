package service

import (
	"errors"
	"time"

	"mall-admin-server/internal/model"
	"mall-admin-server/internal/repository"
	"mall-admin-server/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo   *repository.UserRepo
	RoleRepo   *repository.RoleRepo
	JWTSecret  string
}

func (s *AuthService) Login(username, password string) (string, string, *model.User, error) {
	user, err := s.UserRepo.FindByUsername(username)
	if err != nil {
		return "", "", nil, errors.New("用户名或密码错误")
	}
	if user.Status == 0 {
		return "", "", nil, errors.New("账号已被禁用")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", nil, errors.New("用户名或密码错误")
	}
	accessToken, _ := jwt.GenerateToken(user.ID, user.Username, user.RoleID, s.JWTSecret, 2*time.Hour)
	refreshToken, _ := jwt.GenerateToken(user.ID, user.Username, user.RoleID, s.JWTSecret, 7*24*time.Hour)
	return accessToken, refreshToken, user, nil
}

func (s *AuthService) RefreshToken(tokenStr string) (string, error) {
	claims, err := jwt.ParseToken(tokenStr, s.JWTSecret)
	if err != nil {
		return "", errors.New("refresh token无效")
	}
	newToken, _ := jwt.GenerateToken(claims.UserID, claims.Username, claims.RoleID, s.JWTSecret, 2*time.Hour)
	return newToken, nil
}
