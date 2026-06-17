package router

import (
	"mall-admin-server/internal/handler"
	"mall-admin-server/internal/middleware"
	"mall-admin-server/internal/repository"
	"mall-admin-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(r *gin.Engine, db *gorm.DB, jwtSecret string) {
	r.Use(middleware.CORS(), middleware.Logger())

	// Repos
	userRepo := &repository.UserRepo{DB: db}
	productRepo := &repository.ProductRepo{DB: db}
	categoryRepo := &repository.CategoryRepo{DB: db}
	orderRepo := &repository.OrderRepo{DB: db}
	dashboardRepo := &repository.DashboardRepo{DB: db}
	roleRepo := &repository.RoleRepo{DB: db}

	// Services
	authSvc := &service.AuthService{UserRepo: userRepo, RoleRepo: roleRepo, JWTSecret: jwtSecret}
	userSvc := &service.UserService{Repo: userRepo}
	productSvc := &service.ProductService{ProductRepo: productRepo, CategoryRepo: categoryRepo}
	orderSvc := &service.OrderService{Repo: orderRepo}
	dashboardSvc := &service.DashboardService{Repo: dashboardRepo}

	// Handlers
	authH := &handler.AuthHandler{Svc: authSvc}
	userH := &handler.UserHandler{Svc: userSvc}
	productH := &handler.ProductHandler{Svc: productSvc}
	orderH := &handler.OrderHandler{Svc: orderSvc}
	dashboardH := &handler.DashboardHandler{Svc: dashboardSvc}
	roleH := &handler.RoleHandler{Repo: roleRepo}

	api := r.Group("/api")
	{
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/refresh", authH.Refresh)
	}

	auth := api.Group("", middleware.Auth(jwtSecret))
	{
		auth.GET("/auth/me", authH.Me)

		auth.GET("/users", userH.List)
		auth.GET("/users/:id", userH.Get)
		auth.POST("/users", userH.Create)
		auth.PUT("/users/:id", userH.Update)
		auth.PATCH("/users/:id/status", userH.UpdateStatus)

		auth.GET("/products", productH.List)
		auth.GET("/products/:id", productH.Get)
		auth.POST("/products", productH.Create)
		auth.PUT("/products/:id", productH.Update)
		auth.DELETE("/products/:id", productH.Delete)
		auth.PATCH("/products/:id/status", productH.UpdateStatus)

		auth.GET("/categories", productH.Categories)
		auth.POST("/categories", productH.CreateCategory)
		auth.PUT("/categories/:id", productH.UpdateCategory)
		auth.DELETE("/categories/:id", productH.DeleteCategory)

		auth.GET("/orders", orderH.List)
		auth.GET("/orders/:id", orderH.Get)
		auth.PUT("/orders/:id/status", orderH.UpdateStatus)

		auth.GET("/dashboard/stats", dashboardH.Stats)
		auth.GET("/dashboard/trends", dashboardH.Trends)

		auth.GET("/roles", roleH.List)
		auth.POST("/roles", roleH.Create)
		auth.PUT("/roles/:id", roleH.Update)
		auth.DELETE("/roles/:id", roleH.Delete)
	}
}
