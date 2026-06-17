package handler

import (
	"mall-admin-server/internal/service"
	"mall-admin-server/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{ Svc *service.AuthService }

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请输入用户名和密码")
		return
	}
	access, refresh, user, err := h.Svc.Login(req.Username, req.Password)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
		"user":          user,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	token, err := h.Svc.RefreshToken(req.RefreshToken)
	if err != nil {
		response.Error(c, 401, err.Error())
		return
	}
	response.Success(c, gin.H{"access_token": token})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	roleID, _ := c.Get("role_id")
	response.Success(c, gin.H{"user_id": userID, "username": c.GetString("username"), "role_id": roleID})
}
