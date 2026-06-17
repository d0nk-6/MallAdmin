package repository

import (
	"time"

	"gorm.io/gorm"
)

type DashboardRepo struct{ DB *gorm.DB }

type Stats struct {
	TotalSales   float64 `json:"total_sales"`
	OrderCount   int64   `json:"order_count"`
	UserCount    int64   `json:"user_count"`
	ProductCount int64   `json:"product_count"`
}

type Trend struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
	Count  int64   `json:"count"`
}

func (r *DashboardRepo) GetStats() (*Stats, error) {
	var s Stats
	r.DB.Raw("SELECT COALESCE(SUM(total_amount),0) as total_sales FROM orders WHERE status != 'cancelled'").Scan(&s)
	r.DB.Table("orders").Count(&s.OrderCount)
	r.DB.Table("users").Count(&s.UserCount)
	r.DB.Table("products").Count(&s.ProductCount)
	return &s, nil
}

func (r *DashboardRepo) GetTrends(days int) ([]Trend, error) {
	var trends []Trend
	start := time.Now().AddDate(0, 0, -days)
	r.DB.Raw(
		"SELECT DATE(created_at) as date, COALESCE(SUM(total_amount),0) as amount, COUNT(*) as count FROM orders WHERE created_at >= ? AND status != 'cancelled' GROUP BY DATE(created_at) ORDER BY date",
		start,
	).Scan(&trends)
	return trends, nil
}
