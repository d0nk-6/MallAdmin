package model

import "time"

type Order struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	OrderNo     string      `gorm:"size:32;uniqueIndex" json:"order_no"`
	UserID      uint        `json:"user_id"`
	TotalAmount float64     `gorm:"type:decimal(10,2)" json:"total_amount"`
	Status      string      `gorm:"size:32;default:pending" json:"status"`
	Items       []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	OrderID      uint    `json:"order_id"`
	ProductID    uint    `json:"product_id"`
	ProductName  string  `gorm:"size:128" json:"product_name"`
	ProductImage string  `gorm:"size:256" json:"product_image"`
	Quantity     int     `json:"quantity"`
	Price        float64 `gorm:"type:decimal(10,2)" json:"price"`
}
