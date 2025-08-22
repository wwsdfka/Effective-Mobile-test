package service

import (
	"context"
	"time"

	"subscription-service/internal/model"
	"subscription-service/internal/repository"
)

type SubscriptionService interface {
	CreateSubscription(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error)
	GetSubscription(ctx context.Context, id int) (*model.Subscription, error)
	UpdateSubscription(ctx context.Context, id int, req *model.UpdateSubscriptionRequest) error
	DeleteSubscription(ctx context.Context, id int) error
	ListSubscriptions(ctx context.Context, limit, offset int) ([]*model.Subscription, error)
	GetSummary(ctx context.Context, req *model.SummaryRequest) (*model.SummaryResponse, error)
	HealthCheck(ctx context.Context) (map[string]string, error)
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) HealthCheck(ctx context.Context) (map[string]string, error) {
	return map[string]string{
		"status":    "OK",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "Subscription Service",
		"database":  "connected",
	}, nil
}

func (s *subscriptionService) CreateSubscription(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	subscription := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := s.repo.Create(ctx, subscription); err != nil {
		return nil, err
	}

	return subscription, nil
}

func (s *subscriptionService) GetSubscription(ctx context.Context, id int) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) UpdateSubscription(ctx context.Context, id int, req *model.UpdateSubscriptionRequest) error {
	return s.repo.Update(ctx, id, req)
}

func (s *subscriptionService) DeleteSubscription(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) ListSubscriptions(ctx context.Context, limit, offset int) ([]*model.Subscription, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *subscriptionService) GetSummary(ctx context.Context, req *model.SummaryRequest) (*model.SummaryResponse, error) {
	totalCost, err := s.repo.GetSummary(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.SummaryResponse{
		TotalCost:   totalCost,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
	}, nil
}
