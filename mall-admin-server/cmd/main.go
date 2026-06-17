package main

import (
	"fmt"
	"log"
	"time"

	"mall-admin-server/config"
	"mall-admin-server/internal/model"
	"mall-admin-server/internal/router"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(sqlite.Open(cfg.DBDsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	// Auto migrate
	db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Category{},
		&model.Product{},
		&model.Order{},
		&model.OrderItem{},
	)

	seed(db)

	r := gin.Default()
	router.Setup(r, db, cfg.JWTSecret)

	log.Printf("Server starting on %s", cfg.ServerPort)
	r.Run(cfg.ServerPort)
}

func seed(db *gorm.DB) {
	var count int64
	db.Model(&model.Role{}).Count(&count)
	if count > 0 {
		return
	}

	// Admin role
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	adminRole := model.Role{Name: "管理员", Permissions: `["dashboard","products","orders","users","roles"]`}
	db.Create(&adminRole)

	db.Create(&model.User{
		Username: "admin",
		Password: string(hash),
		Email:    "admin@mall.com",
		RoleID:   adminRole.ID,
		Status:   1,
	})

	// Sample categories
	cats := []model.Category{
		{Name: "电子产品", Sort: 1},
		{Name: "服装鞋帽", Sort: 2},
		{Name: "食品饮料", Sort: 3},
	}
	for i := range cats {
		db.Create(&cats[i])
	}

	// Sample products
	products := []model.Product{
		{Name: "iPhone 15", Description: "苹果手机", Price: 6999, Stock: 100, CategoryID: cats[0].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "MacBook Pro", Description: "苹果笔记本", Price: 14999, Stock: 50, CategoryID: cats[0].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "AirPods Pro", Description: "降噪耳机", Price: 1999, Stock: 200, CategoryID: cats[0].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "Nike 跑鞋", Description: "运动鞋", Price: 899, Stock: 300, CategoryID: cats[1].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "Levi's 牛仔裤", Description: "经典牛仔裤", Price: 499, Stock: 150, CategoryID: cats[1].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "良品铺子坚果", Description: "混合坚果", Price: 99, Stock: 500, CategoryID: cats[2].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "三只松鼠礼盒", Description: "零食礼盒", Price: 128, Stock: 400, CategoryID: cats[2].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
		{Name: "农夫山泉", Description: "矿泉水24瓶装", Price: 48, Stock: 1000, CategoryID: cats[2].ID, Images: `["https://via.placeholder.com/200"]`, Status: 1},
	}
	for i := range products {
		db.Create(&products[i])
	}

	// Sample orders
	statuses := []string{"completed", "completed", "shipped", "paid", "pending"}
	for i := 0; i < 5; i++ {
		product := products[i]
		order := model.Order{
			OrderNo:     fmt.Sprintf("ORD%d%d", time.Now().Unix(), i),
			UserID:      1,
			TotalAmount: product.Price * float64(i+1),
			Status:      statuses[i],
			Items: []model.OrderItem{
				{
					ProductID:    product.ID,
					ProductName:  product.Name,
					ProductImage: "https://via.placeholder.com/200",
					Quantity:     i + 1,
					Price:        product.Price,
				},
			},
		}
		db.Create(&order)
	}

	log.Println("Seed data created successfully")
}
