package repository

import (
	"context"
	"fmt"
	"log"
	"strings"

	"subscription-service/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id int) (*model.Subscription, error)
	Update(ctx context.Context, id int, sub *model.UpdateSubscriptionRequest) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, limit, offset int) ([]*model.Subscription, error)
	GetSummary(ctx context.Context, req *model.SummaryRequest) (int, error)
}

type subscriptionRepo struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
	).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)

	if err != nil {
		log.Printf("Error creating subscription: %v", err)
		return fmt.Errorf("failed to create subscription: %v", err)
	}

	log.Printf("Created subscription with ID %d", sub.ID)
	return nil
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id int) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1
	`

	var sub model.Subscription
	err := r.db.QueryRow(ctx, query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)

	if err != nil {
		log.Printf("Error getting subscription %d: %v", id, err)
		return nil, fmt.Errorf("subscription not found")
	}

	return &sub, nil
}

func (r *subscriptionRepo) Update(ctx context.Context, id int, req *model.UpdateSubscriptionRequest) error {
	query := "UPDATE subscriptions SET "
	params := []interface{}{}
	paramCount := 1
	updates := []string{}

	if req.ServiceName != nil {
		updates = append(updates, fmt.Sprintf("service_name = $%d", paramCount))
		params = append(params, *req.ServiceName)
		paramCount++
	}

	if req.Price != nil {
		updates = append(updates, fmt.Sprintf("price = $%d", paramCount))
		params = append(params, *req.Price)
		paramCount++
	}

	if req.EndDate != nil {
		updates = append(updates, fmt.Sprintf("end_date = $%d", paramCount))
		params = append(params, *req.EndDate)
		paramCount++
	}

	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	updates = append(updates, "updated_at = NOW()")
	query += strings.Join(updates, ", ") + " WHERE id = $" + fmt.Sprintf("%d", paramCount)
	params = append(params, id)

	_, err := r.db.Exec(ctx, query, params...)
	if err != nil {
		log.Printf("Error updating subscription %d: %v", id, err)
		return fmt.Errorf("failed to update subscription: %v", err)
	}

	log.Printf("Updated subscription with ID %d", id)
	return nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM subscriptions WHERE id = $1"
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		log.Printf("Error deleting subscription %d: %v", id, err)
		return fmt.Errorf("failed to delete subscription: %v", err)
	}

	log.Printf("Deleted subscription with ID %d", id)
	return nil
}

func (r *subscriptionRepo) List(ctx context.Context, limit, offset int) ([]*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		log.Printf("Error listing subscriptions: %v", err)
		return nil, fmt.Errorf("failed to list subscriptions: %v", err)
	}
	defer rows.Close()

	var subscriptions []*model.Subscription
	for rows.Next() {
		var sub model.Subscription
		err := rows.Scan(
			&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, &sub)
	}

	return subscriptions, nil
}

func (r *subscriptionRepo) GetSummary(ctx context.Context, req *model.SummaryRequest) (int, error) {
	query := "SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE 1=1"
	params := []interface{}{}
	paramCount := 1

	// Добавляем условия фильтрации
	if req.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", paramCount)
		params = append(params, *req.UserID)
		paramCount++
	}

	if req.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", paramCount)
		params = append(params, *req.ServiceName)
		paramCount++
	}

	// Добавляем условия по датам
	query += fmt.Sprintf(" AND start_date <= $%d", paramCount)
	params = append(params, req.PeriodEnd)
	paramCount++

	query += fmt.Sprintf(" AND (end_date IS NULL OR end_date >= $%d)", paramCount)
	params = append(params, req.PeriodStart)

	var totalCost int
	err := r.db.QueryRow(ctx, query, params...).Scan(&totalCost)
	if err != nil {
		log.Printf("Error calculating summary: %v", err)
		return 0, fmt.Errorf("failed to calculate summary: %v", err)
	}

	return totalCost, nil
}
