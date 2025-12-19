package service

import (
	"context"
        "fmt"

	"github.com/carraigh/subscription-aggregator/internal/model"
	"github.com/carraigh/subscription-aggregator/internal/repository"
	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func New(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, sub *model.Subscription) error {
	if sub.ServiceName == "" {
		return fmt.Errorf("service_name is required")
	}
	if sub.Price <= 0 {
		return fmt.Errorf("price must be > 0")
	}
	if sub.StartDate == "" {
		return fmt.Errorf("start_date (MM-YYYY) is required")
	}
	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context) ([]*model.Subscription, error) {
	return s.repo.List(ctx)
}

func (s *SubscriptionService) UpdateEndDate(ctx context.Context, id uuid.UUID, endDate string) error {
	return s.repo.UpdateEndDate(ctx, id, endDate)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) AggregateSum(ctx context.Context, userID *uuid.UUID, serviceName *string, start, end string) (int, error) {
	return s.repo.AggregateSum(ctx, userID, serviceName, start, end)
}
