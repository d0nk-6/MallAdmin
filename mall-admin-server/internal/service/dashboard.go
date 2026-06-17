package service

import "mall-admin-server/internal/repository"

type DashboardService struct{ Repo *repository.DashboardRepo }

func (s *DashboardService) GetStats() (*repository.Stats, error) { return s.Repo.GetStats() }
func (s *DashboardService) GetTrends(days int) ([]repository.Trend, error) {
	return s.Repo.GetTrends(days)
}
