package handler

import (
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/repository"
	"mall-admin-server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct{ Repo *repository.RoleRepo }

func (h *RoleHandler) List(c *gin.Context) {
	roles, _ := h.Repo.All()
	response.Success(c, roles)
}

func (h *RoleHandler) Create(c *gin.Context) {
	var role model.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	h.Repo.Create(&role)
	response.Success(c, nil)
}

func (h *RoleHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var role model.Role
	c.ShouldBindJSON(&role)
	role.ID = uint(id)
	h.Repo.Update(&role)
	response.Success(c, nil)
}

func (h *RoleHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.Repo.Delete(uint(id))
	response.Success(c, nil)
}
